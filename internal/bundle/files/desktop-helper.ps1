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

$notify = New-Object System.Windows.Forms.NotifyIcon
if (Test-Path -LiteralPath $IconPath) { $notify.Icon = New-Object System.Drawing.Icon($IconPath) }
else { $notify.Icon = [System.Drawing.SystemIcons]::Information }
$notify.Text = "Hook Reminder"
$notify.Visible = $true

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
$dragStart = New-Object System.Drawing.Point
$formStart = New-Object System.Drawing.Point
$picture.add_MouseDown({
  param($sender,$e)
  if ($e.Button -eq [System.Windows.Forms.MouseButtons]::Left) {
    $script:dragging = $true
    $script:dragStart = [System.Windows.Forms.Cursor]::Position
    $script:formStart = $form.Location
  }
})
$picture.add_MouseMove({
  if ($script:dragging) {
    $p = [System.Windows.Forms.Cursor]::Position
    $form.Left = $script:formStart.X + ($p.X - $script:dragStart.X)
    $form.Top = $script:formStart.Y + ($p.Y - $script:dragStart.Y)
  }
})
$picture.add_MouseUp({
  if ($script:dragging) {
    $script:dragging = $false
    @{ x=$form.Left; y=$form.Top } | ConvertTo-Json -Compress | Set-Content -LiteralPath $PositionPath -Encoding UTF8
  }
})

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

$timer = New-Object System.Windows.Forms.Timer
$timer.Interval = 300
$timer.add_Tick({
  try {
    if (Test-Path -LiteralPath $StatePath) {
      $item = Get-Item -LiteralPath $StatePath
      if ($item.LastWriteTimeUtc -ne $script:lastStateWrite) {
        $script:lastStateWrite = $item.LastWriteTimeUtc
        $raw = Get-Content -LiteralPath $StatePath -Raw -Encoding UTF8
        $state = $raw | ConvertFrom-Json
        $form.Width = [Math]::Max(100, [int]$state.width)
        $form.Height = [Math]::Max(100, [int]$state.height)
        $form.Opacity = [Math]::Min(1.0, [Math]::Max(0.2, [double]$state.opacity))
        $form.TopMost = [bool]$state.alwaysOnTop
        if ($null -ne $state.x -and $null -ne $state.y) { $form.Left=[int]$state.x; $form.Top=[int]$state.y; $script:positionInitialized=$true } elseif (!$script:positionInitialized) { $wa=[System.Windows.Forms.Screen]::PrimaryScreen.WorkingArea; $form.Left=$wa.Right-$form.Width-24; $form.Top=$wa.Bottom-$form.Height-24; $script:positionInitialized=$true }
        Load-AnimatedImage ([string]$state.imagePath)
        Set-ClickThrough ([bool]$state.clickThrough)
        $enabled = [bool]$state.enabled
        if ($enabled -and !$script:shown) { $form.Show(); $script:shown=$true }
        if (!$enabled -and $script:shown) { $form.Hide(); $script:shown=$false }
        $eventVersion = [int64]$state.eventVersion
        if ($eventVersion -gt 0 -and $eventVersion -ne $script:lastEventVersion) {
          $script:lastEventVersion = $eventVersion
          if ([bool]$state.systemNotification) {
            $notify.BalloonTipTitle = [string]$state.title
            $notify.BalloonTipText = [string]$state.message
            switch ([string]$state.status) {
              "failed" { $notify.BalloonTipIcon = [System.Windows.Forms.ToolTipIcon]::Error }
              "warning" { $notify.BalloonTipIcon = [System.Windows.Forms.ToolTipIcon]::Warning }
              default { $notify.BalloonTipIcon = [System.Windows.Forms.ToolTipIcon]::Info }
            }
            $notify.ShowBalloonTip(5000)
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
