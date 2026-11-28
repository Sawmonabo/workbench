package machine

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Sawmonabo/workbench/internal/operation"
)

// Prevent unauthorized execution: a project apply runs Workbench's private
// Python with TOML Kit's folder on its import path, so a file of TOML Kit
// another user can change could hold their code, checked or not, by the
// time Python imports it, and it would run as this user. TOML Kit's folder
// must hold nothing others can change, as every tool's folder.
func TestTomlkitRunsOnlyWhenNoOtherUserCanChangeItsFiles(t *testing.T) {
	data, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const member = "tomlkit/__init__.py"
	content := []byte("__version__ = '0'\n")
	var wheel bytes.Buffer
	archive := zip.NewWriter(&wheel)
	writer, err := archive.Create(member)
	if err == nil {
		_, err = writer.Write(content)
	}
	if err == nil {
		err = archive.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	requirements := Requirements{Tomlkit: "0", TomlkitSHA256: operation.SHA256Hex(wheel.Bytes())}
	directory := filepath.Join(data, "tools", "tomlkit", requirements.Tomlkit)
	module := filepath.Join(directory, "lib", member)
	if err = os.MkdirAll(filepath.Dir(module), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, held := range map[string][]byte{
		filepath.Join(directory, "distribution.whl"): wheel.Bytes(),
		module: content,
	} {
		if err = os.WriteFile(path, held, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c := operation.Context{Paths: operation.Paths{Data: data}}
	if _, err = TomlkitPath(c, requirements); err != nil {
		t.Fatalf("a TOML Kit only you can change must run: %v", err)
	}
	if err = os.Chmod(module, 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err = TomlkitPath(c, requirements); err == nil {
		t.Fatal("TOML Kit must not run while others can change " + member)
	}
}
