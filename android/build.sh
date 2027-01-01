#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ANDROID_DIR="$ROOT_DIR/android"
BUILD_DIR="$ANDROID_DIR/build"
DIST_DIR="$ROOT_DIR/dist"

SDK_ROOT="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
if [[ -z "$SDK_ROOT" ]]; then
  echo "ERROR: ANDROID_HOME / ANDROID_SDK_ROOT is not set" >&2
  exit 1
fi

BUILD_TOOLS_DIR="$(find "$SDK_ROOT/build-tools" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -n 1)"
PLATFORM_DIR="$(find "$SDK_ROOT/platforms" -mindepth 1 -maxdepth 1 -type d | grep -E '/android-[0-9]+$' | sort -V | tail -n 1 || true)"
if [[ -z "$PLATFORM_DIR" ]]; then
  PLATFORM_DIR="$(find "$SDK_ROOT/platforms" -mindepth 1 -maxdepth 1 -type d -name 'android-*' | sort -V | tail -n 1)"
fi

if [[ -z "$BUILD_TOOLS_DIR" || -z "$PLATFORM_DIR" ]]; then
  echo "ERROR: Android build-tools or platform jar not found in $SDK_ROOT" >&2
  exit 1
fi

ANDROID_JAR="$PLATFORM_DIR/android.jar"
AAPT2="$BUILD_TOOLS_DIR/aapt2"
D8="$BUILD_TOOLS_DIR/d8"
ZIPALIGN="$BUILD_TOOLS_DIR/zipalign"
APKSIGNER="$BUILD_TOOLS_DIR/apksigner"

echo "Using build-tools: $BUILD_TOOLS_DIR"
echo "Using platform:    $PLATFORM_DIR"

rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/res" "$BUILD_DIR/gen" "$BUILD_DIR/classes" "$BUILD_DIR/dex" "$DIST_DIR"

# 1. Compile XML resources
"$AAPT2" compile --dir "$ANDROID_DIR/res" -o "$BUILD_DIR/res.zip"

# 2. Link resources & generate R.java
"$AAPT2" link \
  --auto-add-overlay \
  -I "$ANDROID_JAR" \
  --manifest "$ANDROID_DIR/AndroidManifest.xml" \
  --java "$BUILD_DIR/gen" \
  -o "$BUILD_DIR/unsigned.apk" \
  "$BUILD_DIR/res.zip"

# 3. Compile Java sources (zero third-party dependencies!)
mapfile -t JAVA_FILES < <(find "$ANDROID_DIR/src" "$BUILD_DIR/gen" -name '*.java')
LAMBDA_STUBS="$BUILD_TOOLS_DIR/core-lambda-stubs.jar"
if [[ -f "$LAMBDA_STUBS" ]]; then
  javac -encoding UTF-8 -source 1.8 -target 1.8 \
    -bootclasspath "$ANDROID_JAR:$LAMBDA_STUBS" \
    -d "$BUILD_DIR/classes" \
    "${JAVA_FILES[@]}"
else
  javac -encoding UTF-8 -source 1.8 -target 1.8 \
    -cp "$ANDROID_JAR" \
    -d "$BUILD_DIR/classes" \
    "${JAVA_FILES[@]}"
fi

# 4. Dex bytecode
mapfile -t CLASS_FILES < <(find "$BUILD_DIR/classes" -name '*.class')
"$D8" --min-api 26 --release --lib "$ANDROID_JAR" --output "$BUILD_DIR/dex" "${CLASS_FILES[@]}"

# 5. Append classes.dex cleanly while preserving resources.arsc uncompressed
python3 - <<PY
import zipfile
with zipfile.ZipFile("$BUILD_DIR/unsigned.apk", "a") as zf:
    zf.write("$BUILD_DIR/dex/classes.dex", "classes.dex", compress_type=zipfile.ZIP_DEFLATED)
PY

# 6. Align (required for Android 11+ uncompressed resources.arsc)
"$ZIPALIGN" -p -f 4 "$BUILD_DIR/unsigned.apk" "$BUILD_DIR/aligned.apk"

# 7. Sign APK (uses ANDROID_KEYSTORE_BASE64 secret if set, else generates a debug keystore)
KEYSTORE="$BUILD_DIR/signing.keystore"
KS_PASS="android"
KEY_ALIAS="androiddebugkey"
KEY_PASS="android"

if [[ -n "${ANDROID_KEYSTORE_BASE64:-}" ]]; then
  echo "$ANDROID_KEYSTORE_BASE64" | base64 -d > "$KEYSTORE"
  KS_PASS="${ANDROID_KEYSTORE_PASS:?Missing ANDROID_KEYSTORE_PASS}"
  KEY_ALIAS="${ANDROID_KEY_ALIAS:?Missing ANDROID_KEY_ALIAS}"
  KEY_PASS="${ANDROID_KEY_PASS:-$KS_PASS}"
else
  keytool -genkeypair -noprompt \
    -alias "$KEY_ALIAS" \
    -keystore "$KEYSTORE" \
    -storepass "$KS_PASS" \
    -keypass "$KEY_PASS" \
    -dname "CN=Winoboard,O=Personal,C=IN" \
    -keyalg RSA -keysize 2048 -validity 10000 >/dev/null 2>&1
fi

"$APKSIGNER" sign \
  --ks "$KEYSTORE" \
  --ks-key-alias "$KEY_ALIAS" \
  --ks-pass "pass:$KS_PASS" \
  --key-pass "pass:$KEY_PASS" \
  --out "$DIST_DIR/Winoboard.apk" \
  "$BUILD_DIR/aligned.apk"

"$APKSIGNER" verify --print-certs "$DIST_DIR/Winoboard.apk"
ls -lh "$DIST_DIR/Winoboard.apk"
