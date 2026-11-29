# Перевыкладка ayzon-exam на mars.cloud со всеми переменными заново: у Mars нет способа поменять одну
# (README, «mars.cloud»). Можно сменить ключ Gemini (новый пишется и в backend/.env) и токен бота.
# Запускать в обычном PowerShell после `npx -y marshub@latest login`:
#   powershell -ExecutionPolicy Bypass -File deploy\mars-redeploy.ps1
$ErrorActionPreference = 'Stop'
$envFile = Join-Path $PSScriptRoot '..\backend\.env'
$app = 'https://ayzon-exam.marsdot.uz'
$botName = 'ayzonexam_bot'

$lines = @(Get-Content $envFile -Encoding UTF8)
$local = @{}
foreach ($line in $lines) {
  if ($line -match '^\s*([A-Z_]+)\s*=\s*(.*)$') { $local[$Matches[1]] = $Matches[2].Trim().Trim('"').Trim("'") }
}
foreach ($k in 'ADMIN_IDS', 'PAY_CARD', 'PAY_CARD_NAME') {
  if (-not $local[$k]) { Write-Host "В backend/.env нет $k — впишите его туда и запустите снова." -ForegroundColor Red; exit 1 }
}

function GeminiOK($key) {
  try { Invoke-RestMethod -Uri 'https://generativelanguage.googleapis.com/v1beta/models?pageSize=1' -Headers @{ 'x-goog-api-key' = $key } | Out-Null; return $true }
  catch { return $false }
}
function BotOf($token) {
  try { return (Invoke-RestMethod -Uri "https://api.telegram.org/bot$token/getMe").result.username }
  catch { return '' }
}

# Ключ Gemini: из .env, если он ещё рабочий, иначе — новый (https://aistudio.google.com/apikey).
$gemini = $local['GEMINI_API_KEY']
if ($gemini -and (GeminiOK $gemini)) {
  Write-Host 'Ключ Gemini из backend/.env рабочий.' -ForegroundColor Green
  $new = (Read-Host 'Новый ключ Gemini (Enter — оставить этот)').Trim()
} else {
  Write-Host 'Ключ Gemini из backend/.env Google не принимает.' -ForegroundColor Yellow
  $new = (Read-Host 'Новый ключ Gemini (aistudio.google.com/apikey → Create API key)').Trim()
  if (-not $new) { Write-Host 'Без рабочего ключа AI не проверит ни Writing, ни Speaking.' -ForegroundColor Red; exit 1 }
}
if ($new) {
  if (-not (GeminiOK $new)) { Write-Host 'Google не принимает и этот ключ — проверьте, что скопирован целиком.' -ForegroundColor Red; exit 1 }
  $gemini = $new
  $found = $false
  $lines = @($lines | ForEach-Object { if ($_ -match '^\s*GEMINI_API_KEY\s*=') { $found = $true; "GEMINI_API_KEY=$new" } else { $_ } })
  if (-not $found) { $lines += "GEMINI_API_KEY=$new" }
  [IO.File]::WriteAllLines((Resolve-Path $envFile), $lines, (New-Object Text.UTF8Encoding $false))
  Write-Host 'Новый ключ Gemini принят и записан в backend/.env.' -ForegroundColor Green
}

# Токен бота: из .env, если он от @ayzonexam_bot, иначе спросить (BotFather → /mybots → API Token).
$token = $local['BOT_TOKEN']
if ((BotOf $token) -ne $botName) {
  $token = (Read-Host "Токен @$botName от BotFather (/mybots → $botName → API Token)").Trim()
  if ((BotOf $token) -ne $botName) { Write-Host "Это не токен @$botName." -ForegroundColor Red; exit 1 }
}

$db = (Read-Host 'DATABASE_URL (дашборд → Базы данных → ayzon-exam-db → «Скопировать URL»)').Trim()
if ($db -notmatch '^postgres(ql)?://\S+@postgres\.marsdot\.uz') { Write-Host 'Это не строка базы Mars (postgres://…@postgres.marsdot.uz…).' -ForegroundColor Red; exit 1 }

# Секрет вебхука — новый: сервер при запуске сам передаёт его Telegram (bot.Setup).
$bytes = New-Object byte[] 32
[Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$secret = -join ($bytes | ForEach-Object { $_.ToString('x2') })

$vars = [ordered]@{
  DATABASE_URL   = $db
  BOT_MODE       = 'webhook'
  PUBLIC_URL     = $app
  WEBAPP_URL     = $app
  GOMEMLIMIT     = '180MiB'
  BOT_TOKEN      = $token
  ADMIN_IDS      = $local['ADMIN_IDS']
  WEBHOOK_SECRET = $secret
  GEMINI_API_KEY = $gemini
  PAY_CARD       = $local['PAY_CARD']
  PAY_CARD_NAME  = $local['PAY_CARD_NAME']
}

function Mask($v) { if ($v.Length -le 8) { return '****' } ; return $v.Substring(0, 4) + '…' + $v.Substring($v.Length - 4) }
Write-Host "`nБудет выложено приложение ayzon-exam с переменными:" -ForegroundColor Cyan
foreach ($k in $vars.Keys) {
  $shown = if ($k -in 'BOT_MODE', 'PUBLIC_URL', 'WEBAPP_URL', 'GOMEMLIMIT', 'ADMIN_IDS', 'PAY_CARD_NAME') { $vars[$k] } else { Mask $vars[$k] }
  Write-Host ('  {0,-15} {1}' -f $k, $shown)
}
if ((Read-Host "`nВыкладываем? (y/N)") -ne 'y') { Write-Host 'Отменено, сервер не тронут.'; exit 0 }

$cmdArgs = @('-y', 'marshub@latest', 'cloud', 'deploy', '--repo', 'https://github.com/ayzon-afk/ayzonexam', '--name', 'ayzon-exam')
foreach ($k in $vars.Keys) { $cmdArgs += '--env'; $cmdArgs += "$k=$($vars[$k])" }
& npx @cmdArgs
Write-Host "`nГотово, если выше нет ошибки. Через 2–3 минуты: @$botName → /speaking." -ForegroundColor Green
