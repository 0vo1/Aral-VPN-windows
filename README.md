# Aral VPN — Windows

کلاینت VPN سبک و مرتب برای ویندوز، با تم قهوه‌ای گرم، پوسته شیشه‌ای و پشتیبانی از پروتکل‌های اصلی.
A clean, warm-toned Windows VPN client built on the mihomo engine.

- **رابط کاربری:** React + TypeScript، شیشه‌ای (acrylic/Mica در ویندوز ۱۱)، پنجره عمودی شبیه گوشی، منوی چهارتایی پایین، تم تیره و روشن، RTL کامل، فارسی و انگلیسی
- **پوسته:** Wails v2 (Go) و WebView2
- **هسته:** [mihomo](https://github.com/MetaCubeX/mihomo) (Clash.Meta) — همان خانواده‌ای که v2rayN و WhiteVPN استفاده می‌کنند
- **الهام:** [WhiteVPN-Desktop](https://github.com/WhiteDNS/WhiteVPN-Desktop) و [v2rayN](https://github.com/2dust/v2rayN)

## ویژگی‌ها

- اتصال با یک کلیک، نمایش سرعت و حجم دانلود/آپلود و مدت اتصال
- **پروتکل‌ها:** VLESS (شامل REALITY و XTLS-Vision)، VMess، Trojan، Shadowsocks (با پلاگین‌های v2ray-plugin / obfs / shadow-tls)، Hysteria2، Hysteria، AnyTLS، SOCKS5، WireGuard و TUIC
- **انتقال‌ها:** TCP، WebSocket، gRPC، HTTP/2 و HTTPUpgrade
- **کانفیگ‌ها:** هر ساب در کارت جداگانه با چهار دکمه — آپدیت ساب، پینگ ساب، حذف ساب و باز کردن لیست کانفیگ‌ها؛ کانفیگ‌هایی که پینگ نمی‌دهند با نشان قرمز «بدون پاسخ» مشخص می‌شوند
- **ساب عمومی:** یک ساب آماده از [Aral-config-free](https://github.com/Aral-Dev/Aral-config-free) که به‌صورت خودکار گرفته و با یک دکمه آپدیت می‌شود
- **افزودن:** دکمه + پایین بخش کانفیگ‌ها — ساب جدید یا کانفیگ تکی
- **افزودن سرور با لینک:** چند لینک در یک خط یا چند خط
- **دو حالت اتصال:** پروکسی سیستم (بدون نیاز به دسترسی مدیر) و تونل کامل TUN (نیازمند اجرا به‌عنوان Administrator)
- **مسیرگذاری:** قاعده‌مند (شبکه محلی و پورت محلی مستقیم، بقیه از تونل)، سراسری یا مستقیم
- **تست پینگ:** تک‌تک، همه‌با‌هم و برای هر ساب؛ پینگ سرور متصل از داخل تونل اندازه‌گیری می‌شود
- **دانلود خودکار هسته:** اگر `mihomo.exe` موجود نباشد، برنامه آخرین نسخه ویندوز را از GitHub دریافت می‌کند
- بازگردانی خودکار تنظیمات پروکسی سیستم پس از قطع اتصال
- تشخیص قطع شدن هسته و پاک‌سازی وضعیت

## ساختار پروژه

```
main.go                       پنجره Wails، تم شیشه‌ای و شفافیت
app.go                        بایندینگ‌های frontend: اتصال، اشتراک، تنظیمات، پینگ
internal/model                مدل داده مشترک
internal/link                 پارس لینک‌های vless/vmess/trojan/ss/hysteria2/anytls/socks/wireguard/tuic
internal/mihomoconf           تبدیل نود به مپ mihomo و ساخت config.yaml
internal/sub                  دریافت و پارس اشتراک (لینک، Base64، Clash YAML)
internal/engine               اجرای هسته، کنترلر REST، آمار ترافیک، نصب هسته
internal/platform             پروکسی سیستم ویندوز (رجیستری) و بررسی Administrator
internal/store                ذخیره state.json
frontend/                     React + TypeScript + Tailwind v4 + Vazirmatn
build/                        آیکون برنامه (SVG، PNG، ICO)
```

## پیش‌نیازها

- Go 1.23 یا بالاتر
- Node.js 20 یا بالاتر
- [Wails CLI](https://wails.io/docs/gettingstarted/installation) ‏(v2)
- WebView2 Runtime (در ویندوز ۱۰/۱۱ معمولاً از پیش نصب است)

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor
```

## ساخت و اجرا

```bash
# اجرای حالت توسعه (hot reload رابط کاربری)
wails dev

# ساخت فایل اجرایی
wails build
# خروجی: build/bin/AralVPN.exe
```

ساخت فقط با Go هم امکان‌پذیر است (ابتدا رابط کاربری را build کنید):

```bash
cd frontend && npm install && npm run build && cd ..
go build -o build/bin/AralVPN.exe .
```

ساخت نسخه ویندوز از لینوکس یا مک (بدون تولید بایندینگ‌های JS، چون این پروژه از `window.go` مستقیم استفاده می‌کند):

```bash
wails build -platform windows/amd64 -skipbindings -trimpath -o AralVPN.exe
```

## آنتی‌ویروس و ویندوز دیفندر

فایل اجرایی امضای دیجیتال (code signing) ندارد؛ چون بیلد بدون گواهی تجاری ساخته می‌شود، ویندوز دیفندر ممکن است آن را به‌اشتباه به‌عنوان تهدید نشان دهد و حذف کند. خود برنامه هیچ رفتار مخفیانه‌ای ندارد: فقط پروکسی سیستم را عوض می‌کند، فایل تنظیمات را در `%APPDATA%\Aral VPN` می‌نویسد و `mihomo.exe` را اجرا می‌کند.

اگر دیفندر فایل را حذف کرد:

1. Windows Security ← Virus & threat protection ← Protection history ← روی مورد پیدا‌شده ← **Restore**
2. Virus & threat protection ← Manage settings ← Exclusions ← **Add an exclusion** ← Folder ← پوشه‌ای که `AralVPN.exe` در آن است
3. به [Microsoft](https://www.microsoft.com/en-us/wdsi/filesubmission) گزارش false positive بدهید تا در تعریف‌های بعدی اصلاح شود

برای بررسی سالم بودن فایل، هش SHA-256 آن را با مقدار منتشرشده مقایسه کنید:

```powershell
Get-FileHash .\AralVPN.exe -Algorithm SHA256
```

خروجی یک فایل مستقل `AralVPN.exe` است؛ نیازی به نصب‌کننده ندارد. برای کار بدون اینترنت،
`mihomo.exe` را کنار آن در همان پوشه بگذارید (برنامه آن را از همان‌جا برمی‌دارد) وگرنه
از دکمه «دانلود هسته» در برنامه استفاده کنید.

نسخه قابل اجرا به `mihomo.exe` نیاز دارد. یا آن را کنار فایل اجرایی / در پوشه `core` بگذارید،
یا از داخل برنامه (صفحه اتصال یا تنظیمات) دکمه «دانلود هسته» را بزنید.

## محل داده‌ها

```
%AppData%\Aral VPN\
  state.json           تنظیمات، اشتراک‌ها و سرورها
  proxy-backup.json    تنظیمات پروکسی سیستم پیش از اتصال
  engine\config.yaml   کانفیگ تولیدشده برای هسته
  engine\core\         mihomo.exe
  engine\logs\core.log گزارش هسته
```

## نکته‌های فنی

- برای هر اتصال یک کانفیگ تک‌نودی تولید می‌شود (مثل رفتار v2rayN)؛ تغییر سرور هسته را در حدود یک ثانیه ری‌استارت می‌کند.
- پورت محلی پیش‌فرض `2080` است و کنترلر روی یک پورت تصادفی محلی با رمز تصادفی گوش می‌دهد.
- مسیرگذاری قاعده‌مند به فایل GeoIP نیاز ندارد و شامل قواعد شبکه محلی و `MATCH` به تونل است.
- در حالت TUN، آداپتور مجازی با stack نوع gvisor ساخته می‌شود.

## محدودیت‌های نسخه فعلی

- آیکون سینی (tray) و اجرا در پس‌زمینه پیاده‌سازی نشده است؛ بستن پنجره برنامه را می‌بندد و تونل قطع می‌شود.
- Kill switch پیاده‌سازی نشده است.
- فایل‌های اجرایی امضا نشده‌اند؛ SmartScreen هشدار می‌دهد.
- در حالت TUN اگر ویندوز خطای نبود `wintun.dll` داد، آن را کنار `mihomo.exe` در پوشه `engine\core` قرار دهید.
- رابط کاربری در این محیط فقط build و typecheck شده و به‌صورت بصری بازبینی نشده است.

## اعتبارها

- هسته: [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo)
- معماری و رفتار الهام‌گرفته از [WhiteVPN-Desktop](https://github.com/WhiteDNS/WhiteVPN-Desktop) و [v2rayN](https://github.com/2dust/v2rayN)

## لایسنس

GNU General Public License v3.0 — فایل [LICENSE](LICENSE).
