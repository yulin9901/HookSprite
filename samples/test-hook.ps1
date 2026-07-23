param(
  [string]$HookUrl = "http://127.0.0.1:18080/hook/db-backup",
  [Parameter(Mandatory=$true)][string]$Token,
  [ValidateSet("success", "failed", "warning", "info")][string]$Status = "success"
)

$body = @{
  status   = $Status
  title    = "PowerShell 测试通知"
  message  = "Hook Reminder 已收到请求"
  host     = $env:COMPUTERNAME
  duration = "3秒"
} | ConvertTo-Json

Invoke-RestMethod `
  -Method Post `
  -Uri $HookUrl `
  -Headers @{ Authorization = "Bearer $Token" } `
  -ContentType "application/json" `
  -Body $body
