# Winoboard

Ultra-lightweight local Wi-Fi typing bridge for **Android → Windows**.  
फोन पर बोलो या लिखो, Enter दबाओ — और टेक्स्ट सीधा Windows के किसी भी खुले बॉक्स में तुरंत पेस्ट हो जाएगा।

- **Hindi, English & Emojis** supported cleanly (clipboard paste + automatic restore of your previous copied text).
- **Zero internet / Zero cloud** — works strictly over local Wi-Fi or your phone's Hotspot.
- **Tiny footprint** — tiny standalone Windows `.exe` (sits silently near the clock) & ultra-light native Android `.apk` (no heavy frameworks).
- **Built-in QR code & Web page** — click the tray icon on Windows to open a QR code link for any phone browser too.
- **Start with Windows** toggle right from the tray right-click menu.

## Downloads

Get the latest ready-to-use files from [Releases](https://github.com/mohan7-byte/winoboard/releases/latest):
- **Windows:** `Winoboard.exe`
- **Android:** `Winoboard.apk`

## Quick Setup (आसान तरीका)

1. **Windows:** `Winoboard.exe` डाउनलोड करके चलाएँ (इंस्टॉल करने की ज़रूरत नहीं)।
   - पहली बार Windows Firewall का पॉप-अप आए तो **Allow** कर दें (Hotspot इस्तेमाल करें तो Private और Public दोनों चुन सकते हैं)।
   - घड़ी के पास नीले **W** आइकन पर राइट-क्लिक करके **Start with Windows** चालू या बंद कर सकते हैं।
   - आइकन पर क्लिक करके **QR Code & Web Link** भी देख सकते हैं (बिना ऐप डाले ब्राउज़र में चलाने के लिए)।
2. **Android:** `Winoboard.apk` डाउनलोड करके इंस्टॉल करें (एक ही Wi-Fi या Hotspot से जुड़े हों)।
   - ऐप खोलते ही यह अपने आप कंप्यूटर ढूंढ लेगा और कीबोर्ड खोल देगा।
   - वॉइस टाइपिंग या कीबोर्ड से लिखकर Enter / ➤ दबाएँ — सीधा Windows में पेस्ट!
   - कभी कनेक्ट न हो तो ऊपर स्टेटस बार पर टैप करके कंप्यूटर का IP (जो Windows ट्रे मेन्यू/QR में दिखता है) डाल दें।

> **Note for APK updates:** By default GitHub Actions signs the APK with a fresh debug keystore if repository signing secrets (`ANDROID_KEYSTORE_BASE64`, etc.) are not set. If Android ever shows "App not installed" when upgrading later, just uninstall the old APK first and install the new one.
