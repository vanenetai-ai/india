$ErrorActionPreference = 'Stop'
$dst = Join-Path $env:TEMP 'india_ssh'
New-Item -ItemType Directory -Force -Path $dst | Out-Null
$key = Join-Path $dst 'id_india'
Copy-Item -LiteralPath 'e:\code\india\private' -Destination $key -Force

# 严格 ACL（仅当前用户）
icacls $key /inheritance:r | Out-Null
icacls $key /grant:r "$env:USERNAME:F" | Out-Null

# 去掉 passphrase（仅在副本上操作）
& ssh-keygen -p -P 'Fw874653357.' -N '' -f $key
Write-Host "OK key=$key"
