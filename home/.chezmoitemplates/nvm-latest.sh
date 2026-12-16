# Print the latest nvm release tag only after GitHub has returned the whole response.
nvm_latest() {
    curl -fsSL --max-time 30 https://api.github.com/repos/nvm-sh/nvm/releases/latest |
        jq -er '.tag_name | strings | select(length > 0)'
}
