
RefreshEnv

# Ensure gum is installed
if(!(Get-Command gum -ErrorAction SilentlyContinue)) {
    Write-Host "`Downloading and Installing gum"
    scoop install charm-gum
    RefreshEnv
} else {
    Write-Host "`gum installed"
}

# Ensure Go is installed
if(!(Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "`Downloading and Installing Go"
    scoop install go
    RefreshEnv
} else {
    Write-Host "`Go installed"
}

# Ensure winget is installed
if(!(Get-Command winget -ErrorAction SilentlyContinue)) {
    Write-Host "`winget not installed. Please install it from the Microsoft Store: https://www.microsoft.com/p/app-installer/9nblggh4nns1"
    exit 1
} else {
    Write-Host "`winget installed"
}

# Install the dotfiles CLI into $(go env GOPATH)\bin, and add that directory to the user PATH
Write-Host "`Installing the dotfiles CLI"
go -C src install ./cmd/dotfiles
$goBin = Join-Path (go env GOPATH) "bin"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if(($userPath -split ";") -notcontains $goBin) {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$goBin", "User")
}
RefreshEnv

Write-Host "`Bootstrap complete! Open a new terminal, then run: dotfiles apply"
