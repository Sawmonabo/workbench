package project

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Sawmonabo/workbench/internal/display"
	"github.com/Sawmonabo/workbench/internal/machine"
	"github.com/Sawmonabo/workbench/internal/operation"
	"github.com/Sawmonabo/workbench/project/gopolicy"
	"github.com/Sawmonabo/workbench/project/pythonpolicy"
	"github.com/Sawmonabo/workbench/project/rustpolicy"
)

// ApplyOptions selects what project apply changes.
type ApplyOptions struct {
	Extensions          bool
	Ignore              bool
	ResolveDependencies bool
	AllowBuildHooks     bool
	CI                  bool
	Hooks               bool
	Dependabot          bool
	// Resolve is the fix line of a plan that needs native resolution and
	// was not given --resolve-dependencies: the same plan with it.
	Resolve operation.Part
}

// Proposal is a project apply plan with the exact changes it approves.
type Proposal struct {
	Plan      operation.Plan           `json:"plan"`
	Inventory *Inventory               `json:"inventory"`
	Warnings  []operation.Warning      `json:"warnings,omitempty"`
	Changes   []operation.TargetChange `json:"-"`
	native    []nativeRequest
	// applied holds the images Workbench last left at project targets.
	applied map[string]operation.Image
	// toml is the manifest adapter, once a policy has needed it.
	toml *tomlAdapter
	// hooks is the lefthook.yml the plan writes, or "".
	hooks string
}

// HooksFile returns the lefthook.yml the plan writes, or "" when it writes
// none. Apply never runs lefthook install; the person does, once per clone.
func (p *Proposal) HooksFile() string { return p.hooks }

type nativeRequest struct {
	Owner   string
	Missing []string
}

// Plan previews configuring the supported uv projects, Go modules and Cargo
// packages and workspaces in c's scope. The proposal is returned with any error so callers can show what
// blocked it.
func Plan(
	ctx context.Context,
	c operation.Context,
	options ApplyOptions,
) (proposal *Proposal, planErr error) {
	defer operation.Annotate(&planErr, "plan project configuration")
	p := &Proposal{Plan: operation.Plan{Scope: c.Scope, Complete: true}}
	defer func() {
		if planErr != nil {
			p.Plan.Complete = false
		}
	}()
	p.Plan.Source = policySource(c.Languages)
	if slices.ContainsFunc(
		c.Languages,
		func(language string) bool { return !slices.Contains(configurable, language) },
	) {
		return p, operation.Fail(
			operation.ExitBlocked,
			"unsupported_language",
			"--language names a language Workbench only inspects",
			operation.Line{Label: "configures", Text: "Python, Go and Rust"},
		)
	}
	inventory, err := Inspect(ctx, c.Scope.Root)
	p.Inventory = inventory
	if _, known := errors.AsType[*operation.Error](err); err != nil && !known &&
		!errors.Is(err, context.Canceled) {
		// The exit code and category of a failure SetError reports.
		return p, operation.Fail(
			operation.ExitFailed,
			"execution",
			"Inventory incomplete or inaccessible",
			operation.Cause(err.Error()),
			operation.FixText("select a narrower readable scope"),
		)
	}
	if err != nil {
		return p, err
	}
	selected := p.selectProjects(c.Languages)
	// A plan that selects nothing is named after the languages it found.
	named := selected
	if len(named) == 0 {
		named = slices.DeleteFunc(slices.Clone(inventory.Projects), func(project Project) bool {
			return len(c.Languages) > 0 && !slices.Contains(c.Languages, project.Language)
		})
	}
	p.Plan.Source = policySource(languagesOf(named))
	p.Plan.Inputs = inventory.inputsList()
	if err = p.blocked(
		"project_scope",
		"Project ownership or requested integration needs review",
		operation.Cause("each prerequisite the plan lists says what stops it"),
		operation.Changed("no file"),
	); err != nil {
		return p, err
	}
	if p.applied, err = operation.LastApplied(c); err != nil {
		return p, err
	}
	python := withLanguage(selected, "python")
	if len(python) > 0 {
		if err = p.addPolicy(ctx, c, options, python); err != nil {
			return p, err
		}
	}
	for _, module := range withLanguage(selected, "go") {
		if err = p.addGoPolicy(c, module); err != nil {
			return p, err
		}
	}
	if roots := rustRoots(selected); len(roots) > 0 {
		if err = p.addRustPolicy(
			ctx,
			c,
			options,
			roots,
			withLanguage(selected, "rust"),
		); err != nil {
			return p, err
		}
	}
	for _, owner := range ownersOf(selected) {
		if err = p.addOwner(c, owner, languagesOf(ownedBy(selected, owner)), options); err != nil {
			return p, err
		}
	}
	if options.CI {
		if err = p.addCI(c, selected); err != nil {
			return p, err
		}
	}
	if options.Hooks || options.Dependabot {
		if err = p.addRepositoryFiles(c, selected, options); err != nil {
			return p, err
		}
	}
	return p, p.finish(c)
}

// configurable lists the languages project apply configures, in the order
// their policies are named.
var configurable = []string{"go", "python", "rust"}

// policyContent returns a configurable language's policy ID and the embedded
// content that ID names.
func policyContent(language string) (id, content string) {
	switch language {
	case "go":
		return gopolicy.ID, string(gopolicy.Golangci) + string(gopolicy.Extensions) +
			gopolicy.Ignore + gopolicy.RecordHeader + string(gopolicy.Hooks) + gopolicy.Ecosystem
	case "rust":
		return rustpolicy.ID, rustpolicy.Lints + rustpolicy.Profile + rustpolicy.Rustfmt +
			string(rustpolicy.Deny) + string(rustpolicy.Mbx) + string(rustpolicy.Extensions) +
			rustpolicy.Ignore + string(rustpolicy.Hooks) + rustpolicy.Ecosystem + adapter
	default:
		return pythonpolicy.ID, pythonpolicy.Policy + string(pythonpolicy.Extensions) +
			pythonpolicy.Ignore + string(pythonpolicy.Hooks) + pythonpolicy.Ecosystem + adapter
	}
}

// policySeparator joins the IDs of a plan's policies into its source's
// release identifier, which allows only letters, digits, ".", "_" and "-".
// Policy IDs hold no "_".
const policySeparator = "_"

// policySource identifies the plan's source by the policies of languages, the
// selected configurable languages (all of them when none is selected): their
// IDs and a digest of the embedded content those IDs name, not the CLI
// release that carries them. A single policy is named by its ID and digested
// alone.
func policySource(languages []string) operation.SourceIdentity {
	if !slices.ContainsFunc(
		languages,
		func(language string) bool { return slices.Contains(configurable, language) },
	) {
		languages = configurable
	}
	var ids, contents []string
	for _, language := range configurable {
		if slices.Contains(languages, language) {
			id, content := policyContent(language)
			ids, contents = append(ids, id), append(contents, content)
		}
	}
	return operation.SourceIdentity{
		Release:       strings.Join(ids, policySeparator),
		ContentDigest: operation.SHA256Hex([]byte(strings.Join(contents, ""))),
	}
}

// PolicyIDs returns the project policy IDs a source's release names, or nil
// when it names a Workbench release instead, as a machine checkpoint does.
func PolicyIDs(release string) []string {
	ids := strings.Split(release, policySeparator)
	for _, id := range ids {
		if id != gopolicy.ID && id != pythonpolicy.ID && id != rustpolicy.ID {
			return nil
		}
	}
	return ids
}

// languagesOf returns the sorted distinct languages of projects.
func languagesOf(projects []Project) []string {
	languages := make([]string, 0, len(projects))
	for _, project := range projects {
		languages = append(languages, project.Language)
	}
	slices.Sort(languages)
	return slices.Compact(languages)
}

// withLanguage returns the projects of one language.
func withLanguage(projects []Project, language string) []Project {
	var result []Project
	for _, project := range projects {
		if project.Language == language {
			result = append(result, project)
		}
	}
	return result
}

// ownedBy returns the projects whose configuration owner is owner.
func ownedBy(projects []Project, owner string) []Project {
	var result []Project
	for _, project := range projects {
		if project.Owner == owner {
			result = append(result, project)
		}
	}
	return result
}

// selectProjects returns the supported projects of the requested languages
// (every configurable language when none is requested). Components of other
// languages are left untouched with a warning, and so are the discovery-only
// Python ones; unsupported uv projects block the plan. An unsupported Go or
// Rust project blocks it only when its language was requested or nothing
// else is selected, so a nested module, crate or go.work never stops another
// language's plan.
func (p *Proposal) selectProjects(languages []string) []Project {
	var selected []Project
	blocked := map[string][]Project{}
	for _, project := range p.Inventory.Projects {
		switch {
		case !slices.Contains(configurable, project.Language):
			p.Warnings = append(
				p.Warnings,
				project.warning("Discovery-only component left untouched: "),
			)
		case len(languages) > 0 && !slices.Contains(languages, project.Language):
			p.Warnings = append(
				p.Warnings,
				project.warning("Component of a language not selected left untouched: "),
			)
		case project.Language != "python" && !project.Supported:
			blocked[project.Language] = append(blocked[project.Language], project)
		case !project.Supported && project.Manager != "uv":
			p.Warnings = append(
				p.Warnings,
				project.unsupported("Discovery-only Python component left untouched: "),
			)
		case !project.Supported:
			p.Plan.Prerequisites = append(
				p.Plan.Prerequisites,
				project.unsupported("Python component not configured: "),
			)
		default:
			selected = append(selected, project)
		}
	}
	for _, language := range []struct{ id, name string }{{"go", "Go"}, {"rust", "Rust"}} {
		chosen := slices.ContainsFunc(
			selected,
			func(project Project) bool { return project.Language == language.id },
		)
		if !chosen && (slices.Contains(languages, language.id) || len(selected) == 0) {
			for _, project := range blocked[language.id] {
				p.Plan.Prerequisites = append(
					p.Plan.Prerequisites,
					project.unsupported(language.name+" component not configured: "),
				)
			}
			continue
		}
		for _, project := range blocked[language.id] {
			p.Warnings = append(
				p.Warnings,
				project.unsupported(language.name+" component left untouched: "),
			)
		}
	}
	if len(selected) == 0 {
		p.Plan.Prerequisites = append(p.Plan.Prerequisites, operation.Warn(noProject(languages)))
	}
	return selected
}

// noProject says what to select when nothing configurable was found.
func noProject(languages []string) string {
	choices := map[string]string{
		"python": "an existing supported uv project or workspace with a shared lockfile",
		"go":     "an existing Go module's folder",
		"rust":   "an existing Cargo package's or workspace root's folder",
	}
	var named []string
	for _, language := range []string{"python", "go", "rust"} {
		if len(languages) == 0 || slices.Contains(languages, language) {
			named = append(named, choices[language])
		}
	}
	if len(named) == 1 {
		return "Select " + named[0]
	}
	return "Select " + strings.Join(named[:len(named)-1], ", ") + ", or " + named[len(named)-1]
}

// blocked fails the plan while prerequisites remain, with message its
// headline and parts its body.
func (p *Proposal) blocked(category, message string, parts ...operation.Part) error {
	if len(p.Plan.Prerequisites) == 0 {
		return nil
	}
	return operation.Fail(operation.ExitBlocked, category, message, parts...)
}

// addPolicy merges the Python policy into each selected manifest through the
// private TOML Kit adapter.
func (p *Proposal) addPolicy(
	ctx context.Context,
	c operation.Context,
	options ApplyOptions,
	selected []Project,
) error {
	tool, err := p.adapter(ctx, c, options)
	if err != nil {
		return err
	}
	documents := make([]adapterDocument, len(selected))
	for i, project := range selected {
		if err = checkRecord(
			filepath.Join(project.Root, "pyproject.toml"),
			project.metadata,
			[]string{"tool", "workbench"},
		); err != nil {
			return err
		}
		documents[i] = adapterDocument{
			Path:       filepath.Join(project.Root, "pyproject.toml"),
			Source:     string(p.Inventory.inputs[filepath.Join(project.Root, "pyproject.toml")]),
			Policy:     pythonpolicy.Policy,
			PolicyID:   pythonpolicy.ID,
			Provenance: []string{"tool", "workbench"},
			Ruff:       true,
		}
	}
	rendered, err := tool.transform(ctx, c, documents)
	if err != nil {
		return err
	}
	for i, project := range selected {
		if err = p.add(
			c,
			filepath.Join(project.Root, "pyproject.toml"),
			[]byte(rendered[i]),
			"Merge missing Python policy while preserving existing rule choices and application metadata",
		); err != nil {
			return err
		}
	}
	return nil
}

func ownersOf(projects []Project) []string {
	owners := make([]string, 0, len(projects))
	for _, project := range projects {
		owners = append(owners, project.Owner)
	}
	slices.Sort(owners)
	return slices.Compact(owners)
}

// addOwner plans what belongs to one policy owner, which configures
// languages: resolving its missing Python checks and the optional extension
// and ignore merges, which combine every language's entries into one edit.
func (p *Proposal) addOwner(
	c operation.Context,
	owner string,
	languages []string,
	options ApplyOptions,
) error {
	if slices.Contains(languages, "python") {
		data, err := p.Inventory.read(filepath.Join(owner, "pyproject.toml"))
		if err != nil {
			return err
		}
		doc, err := decodeTOML(data)
		if err != nil {
			return err
		}
		if missing := missingTools(doc); len(missing) > 0 {
			if err = p.addResolution(c, owner, missing, options); err != nil {
				return err
			}
		}
	}
	if options.Extensions {
		if err := p.merge(
			c,
			filepath.Join(owner, ".vscode", "extensions.json"),
			mergeExtensions(extensionPolicy(languages)),
			"Merge reviewed unique extension recommendations; does not install extensions",
		); err != nil {
			return err
		}
	}
	if options.Ignore {
		if err := p.merge(
			c,
			filepath.Join(owner, ".gitignore"),
			mergeIgnore(ignoreEntries(languages)),
			ignoreDescription(languages),
		); err != nil {
			return err
		}
	}
	if options.Extensions {
		return p.warnIgnoredExtensions(owner)
	}
	return nil
}

// addResolution plans native uv resolution of the checks missing at owner, or
// asks for --resolve-dependencies when it was not selected.
func (p *Proposal) addResolution(
	c operation.Context,
	owner string,
	missing []string,
	options ApplyOptions,
) error {
	if !options.ResolveDependencies {
		p.Plan.Prerequisites = append(
			p.Plan.Prerequisites,
			operation.Warn(
				"Missing development checks at "+display.Path(
					owner,
				)+": "+strings.Join(
					missing,
					", ",
				),
				operation.Cause("uv resolves them, and only --resolve-dependencies approves that"),
				options.Resolve,
			),
		)
		return nil
	}
	if p.Inventory.owned(owner, customUVSettings) {
		p.Plan.Prerequisites = append(
			p.Plan.Prerequisites,
			operation.Warn(
				"Custom uv resolution settings at "+display.Path(owner)+
					" need a native integration review",
				operation.Kept("the settings, neither ignored nor converted"),
			),
		)
	}
	if !options.AllowBuildHooks && p.Inventory.owned(owner, unsafeResolution) {
		p.Plan.Prerequisites = append(
			p.Plan.Prerequisites,
			operation.Warn(
				"Resolving "+display.Path(owner)+" needs --allow-build-hooks and review",
				operation.Cause(
					"it uses dynamic metadata, local sources or nonstandard uv resolution",
				),
			),
		)
	}
	p.native = append(p.native, nativeRequest{Owner: owner, Missing: missing})
	// Native resolution may change only these two declared files. Bind their
	// current images even when the policy transform itself is unchanged.
	for _, path := range []string{filepath.Join(owner, "pyproject.toml"), filepath.Join(owner, "uv.lock")} {
		if err := p.bind(c, path); err != nil {
			return err
		}
		p.Plan.Edits = append(
			p.Plan.Edits,
			operation.Edit{
				Path:        path,
				Action:      "native-resolution",
				Description: "Native uv may update this exact manifest/lockfile after approved dependency resolution",
			},
		)
	}
	privilege := "user; build code not selected"
	if options.AllowBuildHooks {
		privilege = "user; project and third-party build code may run"
	}
	p.Plan.Effects = append(
		p.Plan.Effects,
		operation.Effect{
			Name:        "uv-dependency-resolution",
			Description: "Resolve missing development tools with native uv in private staging, downloading package metadata",
			Privilege:   privilege,
			Recovery:    "Revert restores pyproject.toml and uv.lock, not caches, downloads or code that ran",
		},
	)
	return nil
}

// finish binds the proposed images and recovery terms into the plan and fails
// while prerequisites remain.
func (p *Proposal) finish(c operation.Context) error {
	images, err := operation.CheckpointImages(c, p.Changes)
	if err != nil {
		return err
	}
	p.Plan.Inputs = append(p.Plan.Inputs, images)
	for _, change := range p.Changes {
		p.Plan.Inputs = append(
			p.Plan.Inputs,
			operation.Input{Name: change.Path, Digest: operation.ImageDigest(change.Before)},
		)
	}
	p.Plan.RecoveryLimits = []string{
		"Revert puts back the project's saved files only, not dependency caches, downloads or what commands ran",
	}
	if len(p.Changes) > 0 || len(p.native) > 0 {
		retention, err := operation.RetentionEffect(c)
		if err != nil {
			return err
		}
		if retention != nil {
			p.Plan.Effects = append(p.Plan.Effects, *retention)
		}
	}
	hasUV := slices.ContainsFunc(
		p.Plan.Dependencies,
		func(dep operation.Dependency) bool { return dep.Name == "uv" },
	)
	if len(p.native) > 0 && !hasUV {
		p.Plan.Prerequisites = append(
			p.Plan.Prerequisites,
			operation.Warn(
				"Qualified uv is required for native dependency resolution",
				machine.InstallFix(c)...),
		)
	}
	return p.blocked(
		"prerequisites",
		"Project prerequisites remain",
		operation.Cause("each prerequisite the plan lists says what clears it"),
	)
}

// change returns the proposed change to path, or nil.
func (p *Proposal) change(path string) *operation.TargetChange {
	i := slices.IndexFunc(
		p.Changes,
		func(change operation.TargetChange) bool { return change.Path == path },
	)
	if i < 0 {
		return nil
	}
	return &p.Changes[i]
}

// bind records path's current image as an unchanged target unless a change
// already covers it.
func (p *Proposal) bind(c operation.Context, path string) error {
	if p.change(path) != nil {
		return nil
	}
	image, err := operation.ReadImage(c, path)
	if err != nil {
		return err
	}
	p.Changes = append(p.Changes, operation.TargetChange{Path: path, Before: image, After: image})
	return nil
}

// merge proposes merging path's current content with its policy.
func (p *Proposal) merge(
	c operation.Context,
	path string,
	merge func([]byte) ([]byte, error),
	description string,
) error {
	before, err := readMetadata(path)
	if err != nil {
		return err
	}
	merged, err := merge(before)
	if err != nil {
		return err
	}
	return p.add(c, path, merged, description)
}

// add proposes data as path's new content. Proposals for the same path must
// agree; unchanged content adds nothing.
func (p *Proposal) add(c operation.Context, path string, data []byte, description string) error {
	if existing := p.change(path); existing != nil {
		if bytes.Equal(existing.After.Data, data) {
			return nil
		}
		return operation.Fail(
			operation.ExitConflict,
			"project_conflict",
			"Selected policies propose conflicting changes to a shared file",
		)
	}
	before, err := operation.ReadImage(c, path)
	if err != nil {
		return err
	}
	if before.Kind != operation.ImageAbsent && before.Kind != operation.ImageFile {
		return operation.Fail(
			operation.ExitBlocked,
			"project_target",
			"Project edits require regular files",
		)
	}
	if before.Kind == operation.ImageFile && bytes.Equal(before.Data, data) {
		return nil
	}
	if err = p.addParent(c, path); err != nil {
		return err
	}
	mode := uint32(0o644)
	if before.Kind == operation.ImageFile {
		mode = before.Mode
	}
	after, err := operation.ImageWithGroup(
		c,
		path,
		operation.Carried(
			before,
			operation.Image{Kind: operation.ImageFile, Mode: mode, Data: data},
		),
	)
	if err != nil {
		return err
	}
	p.Changes = append(p.Changes, operation.TargetChange{Path: path, Before: before, After: after})
	var last *operation.Image
	if image, ok := p.applied[path]; ok {
		last = &image
	}
	p.Plan.Edits = append(p.Plan.Edits, operation.Edit{
		Path:        path,
		Action:      "merge",
		Description: description,
		Summary:     operation.ChangeSummary(before, after, last),
	})
	return nil
}

// addParent proposes creating path's missing parent directory inside the
// selected root.
func (p *Proposal) addParent(c operation.Context, path string) error {
	parent := filepath.Dir(path)
	if parent == c.Scope.Root || p.change(parent) != nil {
		return nil
	}
	if _, err := os.Lstat(parent); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if !operation.Within(c.Scope.Root, filepath.Dir(parent)) {
		return operation.Fail(
			operation.ExitBlocked,
			"project_scope",
			"Unsupported parent directory creation",
		)
	}
	before, err := operation.ReadImage(c, parent)
	if err != nil {
		return err
	}
	after, err := operation.ImageWithGroup(
		c,
		parent,
		operation.Image{Kind: operation.ImageDirectory, Mode: 0o755},
	)
	if err != nil {
		return err
	}
	p.Changes = append(
		p.Changes,
		operation.TargetChange{Path: parent, Before: before, After: after},
	)
	return nil
}

func missingTools(doc map[string]any) []string {
	found := devRequirements(doc)
	var missing []string
	for _, name := range []string{"ruff", "basedpyright"} {
		if !found[name] {
			missing = append(missing, name)
		}
	}
	return missing
}

// devRequirements returns the normalized names the dev dependency group lists,
// with the groups it includes, and tool.uv.dev-dependencies.
func devRequirements(doc map[string]any) map[string]bool {
	found := map[string]bool{}
	groups := table(doc["dependency-groups"])
	// Preserve other groups and existing versions. The default dev group is the
	// only dependency owner this policy adds to; include-group is expanded.
	var collect func(string, map[string]bool)
	collect = func(name string, seen map[string]bool) {
		if seen[name] {
			return
		}
		seen[name] = true
		for _, entry := range array(groups[name]) {
			if value, ok := entry.(string); ok {
				found[requirementName(value)] = true
			} else if include, ok := table(entry)["include-group"].(string); ok {
				collect(include, seen)
			}
		}
	}
	collect("dev", map[string]bool{})
	for _, value := range stringsOf(nested(doc, "tool", "uv")["dev-dependencies"]) {
		found[requirementName(value)] = true
	}
	return found
}

func array(value any) []any { result, _ := value.([]any); return result }

// nameSeparators matches the runs PEP 503 normalization collapses to "-".
var nameSeparators = regexp.MustCompile(`[-_.]+`)

// requirementName returns the normalized project name of a PEP 508 requirement.
func requirementName(value string) string {
	end := strings.IndexAny(value, " <>=!~;[@")
	if end >= 0 {
		value = value[:end]
	}
	return nameSeparators.ReplaceAllString(strings.ToLower(value), "-")
}

// owned reports whether check holds for any Python project that owner owns.
func (r *Inventory) owned(owner string, check func(doc map[string]any) bool) bool {
	return slices.ContainsFunc(r.Projects, func(project Project) bool {
		return project.Owner == owner && project.Language == "python" && check(project.metadata)
	})
}

// customUVSettings reports [tool.uv] settings beyond workspace membership and
// sources, which native resolution would apply without review.
func customUVSettings(doc map[string]any) bool {
	for key := range nested(doc, "tool", "uv") {
		switch key {
		case "workspace", "sources", "dev-dependencies", "managed", "package":
		default:
			return true
		}
	}
	return false
}

// unsafeResolution reports metadata that resolution may only handle by building
// or fetching project code: dynamic fields, custom uv settings, non-workspace
// sources and direct URL requirements.
func unsafeResolution(doc map[string]any) bool {
	project := nested(doc, "project")
	if len(stringsOf(project["dynamic"])) > 0 || customUVSettings(doc) {
		return true
	}
	for _, source := range nested(doc, "tool", "uv", "sources") {
		if item := table(source); len(item) != 1 || item["workspace"] != true {
			return true
		}
	}
	requirements := stringsOf(project["dependencies"])
	for _, groups := range []map[string]any{table(project["optional-dependencies"]), table(doc["dependency-groups"])} {
		for _, group := range groups {
			requirements = append(requirements, stringsOf(group)...)
		}
	}
	return slices.ContainsFunc(
		requirements,
		func(requirement string) bool { return strings.Contains(requirement, "@") },
	)
}
