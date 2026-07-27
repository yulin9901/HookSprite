param(
  [Parameter(Mandatory=$true)][string]$StatePath,
  [Parameter(Mandatory=$true)][string]$CommandPath,
  [Parameter(Mandatory=$true)][string]$PositionPath,
  [Parameter(Mandatory=$true)][string]$IconPath
)

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class HookReminderNative {
  [DllImport("user32.dll", SetLastError=true)] public static extern int GetWindowLong(IntPtr hWnd, int nIndex);
  [DllImport("user32.dll", SetLastError=true)] public static extern int SetWindowLong(IntPtr hWnd, int nIndex, int dwNewLong);
  public const int GWL_EXSTYLE = -20;
  public const int WS_EX_TRANSPARENT = 0x20;
  public const int WS_EX_LAYERED = 0x80000;
  public const int WS_EX_TOOLWINDOW = 0x80;
}
"@

function Write-Command([string]$name) {
  @{ command = $name; timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds() } |
    ConvertTo-Json -Compress | Set-Content -LiteralPath $CommandPath -Encoding UTF8
}

function Save-Position {
  @{ x=$form.Left; y=$form.Top } | ConvertTo-Json -Compress | Set-Content -LiteralPath $PositionPath -Encoding UTF8
}

$notify = New-Object System.Windows.Forms.NotifyIcon
if (Test-Path -LiteralPath $IconPath) { $notify.Icon = New-Object System.Drawing.Icon($IconPath) }
else { $notify.Icon = [System.Drawing.SystemIcons]::Information }
$notify.Text = "Hook Reminder"
$notify.Visible = $true

function Show-NativeToast([string]$title, [string]$message) {
  try {
    Add-Type -AssemblyName System.Runtime.WindowsRuntime -ErrorAction SilentlyContinue
    $xml = New-Object Windows.Data.Xml.Dom.XmlDocument
    $safeTitle = [System.Security.SecurityElement]::Escape([string]$title)
    $safeMessage = [System.Security.SecurityElement]::Escape([string]$message)
    $xml.LoadXml("<toast><visual><binding template='ToastGeneric'><text>$safeTitle</text><text>$safeMessage</text></binding></visual></toast>")
    $toast = New-Object Windows.UI.Notifications.ToastNotification $xml
    [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("HookSprite").Show($toast)
    return $true
  } catch {
    return $false
  }
}

$menu = New-Object System.Windows.Forms.ContextMenuStrip
$openItem = $menu.Items.Add("Open main window")
$toggleItem = $menu.Items.Add("Show/Hide desktop character")
$menu.Items.Add((New-Object System.Windows.Forms.ToolStripSeparator)) | Out-Null
$exitItem = $menu.Items.Add("Exit")
$notify.ContextMenuStrip = $menu
$openItem.add_Click({ Write-Command "open-ui" })
$toggleItem.add_Click({ Write-Command "toggle-character" })
$exitItem.add_Click({ Write-Command "quit"; [System.Windows.Forms.Application]::Exit() })
$notify.add_DoubleClick({ Write-Command "open-ui" })

$form = New-Object System.Windows.Forms.Form
$form.FormBorderStyle = [System.Windows.Forms.FormBorderStyle]::None
$form.ShowInTaskbar = $false
$form.TopMost = $true
$form.StartPosition = [System.Windows.Forms.FormStartPosition]::Manual
$form.BackColor = [System.Drawing.Color]::Fuchsia
$form.TransparencyKey = [System.Drawing.Color]::Fuchsia
$form.Width = 220
$form.Height = 220
$form.Opacity = 0.96

$picture = New-Object System.Windows.Forms.PictureBox
$picture.Dock = [System.Windows.Forms.DockStyle]::Fill
$picture.SizeMode = [System.Windows.Forms.PictureBoxSizeMode]::Zoom
$picture.BackColor = [System.Drawing.Color]::Fuchsia
$form.Controls.Add($picture)

$dragging = $false
$momentum = $false
$velocityX = 0.0
$velocityY = 0.0
$lastPointer = New-Object System.Drawing.Point
$cycleStates = @("idle", "running", "waving", "waiting", "review", "jumping", "success", "warning", "failed")
$cycleIndex = -1
$petStateOverride = $false
$script:lastState = $null
$script:lastStateStatus = ""
$script:lastStateEventVersion = -1
$picture.add_MouseDown({
  param($sender,$e)
  if ($e.Button -eq [System.Windows.Forms.MouseButtons]::Left) {
    $script:dragging = $true
    $script:momentum = $false
    $script:velocityX = 0
    $script:velocityY = 0
    $script:lastPointer = [System.Windows.Forms.Cursor]::Position
  } elseif ($e.Button -eq [System.Windows.Forms.MouseButtons]::Right) {
    $script:petStateOverride = $true
    $script:cycleIndex = ($script:cycleIndex + 1) % $script:cycleStates.Count
    if ($null -ne $script:lastState) { Show-PetState $script:cycleStates[$script:cycleIndex] }
  }
})
$picture.add_MouseMove({
  if ($script:dragging) {
    $p = [System.Windows.Forms.Cursor]::Position
    $dx = $p.X - $script:lastPointer.X
    $dy = $p.Y - $script:lastPointer.Y
    $form.Left += $dx
    $form.Top += $dy
    $script:velocityX = [Math]::Max(-32, [Math]::Min(32, $dx * 1.2))
    $script:velocityY = [Math]::Max(-32, [Math]::Min(32, $dy * 1.2))
    $script:lastPointer = $p
  }
})
$picture.add_MouseUp({
  if ($script:dragging) {
    $script:dragging = $false
    $script:momentum = ([Math]::Abs($script:velocityX) -gt 1 -or [Math]::Abs($script:velocityY) -gt 1)
  }
})
$picture.add_DoubleClick({ Write-Command "open-ui" })

$currentImage = $null
$currentStream = $null
$currentImagePath = ""
$lastStateWrite = [DateTime]::MinValue
$lastEventVersion = -1
$shown = $false
$positionInitialized = $false

function Set-ClickThrough([bool]$enabled) {
  $handle = $form.Handle
  $style = [HookReminderNative]::GetWindowLong($handle, [HookReminderNative]::GWL_EXSTYLE)
  $style = $style -bor [HookReminderNative]::WS_EX_LAYERED -bor [HookReminderNative]::WS_EX_TOOLWINDOW
  if ($enabled) { $style = $style -bor [HookReminderNative]::WS_EX_TRANSPARENT }
  else { $style = $style -band (-bnot [HookReminderNative]::WS_EX_TRANSPARENT) }
  [HookReminderNative]::SetWindowLong($handle, [HookReminderNative]::GWL_EXSTYLE, $style) | Out-Null
}

function Load-AnimatedImage([string]$path) {
  if ([string]::IsNullOrWhiteSpace($path) -or !(Test-Path -LiteralPath $path)) { return }
  if ($path -eq $script:currentImagePath) { return }
  try {
    $bytes = [System.IO.File]::ReadAllBytes($path)
    $stream = New-Object System.IO.MemoryStream(,$bytes)
    $image = [System.Drawing.Image]::FromStream($stream)
    $oldImage = $script:currentImage
    $oldStream = $script:currentStream
    $picture.Image = $image
    $script:currentImage = $image
    $script:currentStream = $stream
    $script:currentImagePath = $path
    if ($null -ne $oldImage) { $oldImage.Dispose() }
    if ($null -ne $oldStream) { $oldStream.Dispose() }
  } catch {}
}

function Show-PetState([string]$status) {
  if ($null -eq $script:lastState) { return }
  $path = $null
  if ($null -ne $script:lastState.animationPaths) { $path = [string]$script:lastState.animationPaths.$status }
  if ([string]::IsNullOrWhiteSpace($path)) { $path = [string]$script:lastState.imagePath }
  Load-AnimatedImage $path
}

function Set-DefaultPosition {
  $wa = [System.Windows.Forms.Screen]::FromPoint([System.Windows.Forms.Cursor]::Position).WorkingArea
  $form.Left = $wa.Right - $form.Width - 24
  $form.Top = $wa.Bottom - $form.Height - 24
}

$timer = New-Object System.Windows.Forms.Timer
$timer.Interval = 300
$timer.add_Tick({
  try {
    if ($script:momentum -and !$script:dragging) {
      $form.Left += [int][Math]::Round($script:velocityX)
      $form.Top += [int][Math]::Round($script:velocityY)
      $script:velocityX *= 0.82
      $script:velocityY *= 0.82
      $wa = [System.Windows.Forms.Screen]::FromControl($form).WorkingArea
      $form.Left = [Math]::Max($wa.Left, [Math]::Min($wa.Right - $form.Width, $form.Left))
      $form.Top = [Math]::Max($wa.Top, [Math]::Min($wa.Bottom - $form.Height, $form.Top))
      if ([Math]::Abs($script:velocityX) -lt 0.7 -and [Math]::Abs($script:velocityY) -lt 0.7) {
        $script:momentum = $false
        if ($form.Left -lt ($wa.Left + 34)) { $form.Left = $wa.Left }
        elseif ($form.Left + $form.Width -gt ($wa.Right - 34)) { $form.Left = $wa.Right - $form.Width }
        Save-Position
      }
    }
    if (Test-Path -LiteralPath $StatePath) {
      $item = Get-Item -LiteralPath $StatePath
      if ($item.LastWriteTimeUtc -ne $script:lastStateWrite) {
        $script:lastStateWrite = $item.LastWriteTimeUtc
        $raw = Get-Content -LiteralPath $StatePath -Raw -Encoding UTF8
        $state = $raw | ConvertFrom-Json
        $script:lastState = $state
        $eventVersion = [int64]$state.eventVersion
        if ($script:lastStateStatus -ne [string]$state.status -or $script:lastStateEventVersion -ne $eventVersion) {
          $script:petStateOverride = $false
          $script:cycleIndex = -1
          $script:lastStateStatus = [string]$state.status
          $script:lastStateEventVersion = $eventVersion
        }
        $form.Width = [Math]::Max(100, [int]$state.width)
        $form.Height = [Math]::Max(100, [int]$state.height)
        $form.Opacity = [Math]::Min(1.0, [Math]::Max(0.2, [double]$state.opacity))
        $form.TopMost = [bool]$state.alwaysOnTop
        if ($null -ne $state.x -and $null -ne $state.y) { $form.Left=[int]$state.x; $form.Top=[int]$state.y; $script:positionInitialized=$true } elseif (!$script:positionInitialized) { Set-DefaultPosition; $script:positionInitialized=$true }
        $displayStatus = [string]$state.status
        if ($script:petStateOverride) { $displayStatus = $script:cycleStates[$script:cycleIndex] }
        $displayPath = $null
        if ($null -ne $state.animationPaths) { $displayPath = [string]$state.animationPaths.$displayStatus }
        if ([string]::IsNullOrWhiteSpace($displayPath)) { $displayPath = [string]$state.imagePath }
        Load-AnimatedImage $displayPath
        Set-ClickThrough ([bool]$state.clickThrough)
        $enabled = [bool]$state.enabled
        if ($enabled -and !$script:shown) { $form.Show(); $script:shown=$true }
        if (!$enabled -and $script:shown) { $form.Hide(); $script:shown=$false }
        if ($eventVersion -gt 0 -and $eventVersion -ne $script:lastEventVersion) {
          $script:lastEventVersion = $eventVersion
          if ([bool]$state.systemNotification) {
            if (!(Show-NativeToast ([string]$state.title) ([string]$state.message))) {
              $notify.BalloonTipTitle = [string]$state.title
              $notify.BalloonTipText = [string]$state.message
              $notify.ShowBalloonTip(5000)
            }
          }
          if ([bool]$state.sound -and (Test-Path -LiteralPath ([string]$state.soundPath))) {
            try { (New-Object System.Media.SoundPlayer([string]$state.soundPath)).Play() } catch {}
          }
        }
      }
    }
  } catch {}
})
$timer.Start()

$form.add_FormClosing({ param($sender,$e) if ($e.CloseReason -eq [System.Windows.Forms.CloseReason]::UserClosing) { $e.Cancel=$true; $form.Hide(); $script:shown=$false } })
[System.Windows.Forms.Application]::Run()
$timer.Stop()
$notify.Visible = $false
$notify.Dispose()
if ($null -ne $currentImage) { $currentImage.Dispose() }
if ($null -ne $currentStream) { $currentStream.Dispose() }
$form.Dispose()
