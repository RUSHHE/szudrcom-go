#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
GO_BIN="${GO_BIN:-go}"
PO2LMO_BIN="${PO2LMO_BIN:-po2lmo}"
VERSION="${VERSION:-1.0.0}"
RELEASE="${RELEASE:-2}"
OUT_DIR="${OUT_DIR:-$ROOT_DIR/dist}"

# Default targets: "apk_arch:goarch:gomips"
# Override with TARGETS="..." if building a single arch.
DEFAULT_TARGETS="mipsel_24kc:mipsle:softfloat aarch64_cortex-a53:arm64: aarch64_generic:arm64: x86_64:amd64:"
TARGETS="${TARGETS:-$DEFAULT_TARGETS}"

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR/stage-luci/www/luci-static/resources/view/szudrcom-go" \
         "$OUT_DIR/stage-luci/usr/share/luci/menu.d" \
         "$OUT_DIR/stage-luci/usr/share/rpcd/acl.d" \
         "$OUT_DIR/stage-luci/usr/share/ucitrack" \
         "$OUT_DIR/stage-i18n/usr/lib/lua/luci/i18n" \
         "$OUT_DIR/apk" \
         "$OUT_DIR/ipk"

echo "[1/4] Staging LuCI files & compiling Simplified Chinese translation (.lmo)..."
cp "$ROOT_DIR/openwrt/luci/luci-app-szudrcom-go/htdocs/luci-static/resources/view/szudrcom-go/config.js" \
   "$OUT_DIR/stage-luci/www/luci-static/resources/view/szudrcom-go/"
cp "$ROOT_DIR/openwrt/luci/luci-app-szudrcom-go/htdocs/luci-static/resources/view/szudrcom-go/log.js" \
   "$OUT_DIR/stage-luci/www/luci-static/resources/view/szudrcom-go/"
cp "$ROOT_DIR/openwrt/luci/luci-app-szudrcom-go/root/usr/share/luci/menu.d/luci-app-szudrcom-go.json" \
   "$OUT_DIR/stage-luci/usr/share/luci/menu.d/"
cp "$ROOT_DIR/openwrt/luci/luci-app-szudrcom-go/root/usr/share/rpcd/acl.d/luci-app-szudrcom-go.json" \
   "$OUT_DIR/stage-luci/usr/share/rpcd/acl.d/"
cp "$ROOT_DIR/openwrt/luci/luci-app-szudrcom-go/root/usr/share/ucitrack/luci-app-szudrcom-go.json" \
   "$OUT_DIR/stage-luci/usr/share/ucitrack/"

"$PO2LMO_BIN" \
  "$ROOT_DIR/openwrt/luci/luci-app-szudrcom-go/po/zh_Hans/szudrcom-go.po" \
  "$OUT_DIR/stage-i18n/usr/lib/lua/luci/i18n/szudrcom-go.zh-cn.lmo"

cat > "$OUT_DIR/core-post-install.sh" << 'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
[ -x /etc/init.d/szudrcom-go ] && /etc/init.d/szudrcom-go enable >/dev/null 2>&1 || true
[ -x /etc/init.d/szudrcom-go ] && /etc/init.d/szudrcom-go restart >/dev/null 2>&1 || true
[ -x /sbin/reload_config ] && /sbin/reload_config >/dev/null 2>&1 || true
exit 0
EOF
cat > "$OUT_DIR/core-post-deinstall.sh" << 'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
[ -x /etc/init.d/szudrcom-go ] && /etc/init.d/szudrcom-go stop >/dev/null 2>&1 || true
[ -x /etc/init.d/szudrcom-go ] && /etc/init.d/szudrcom-go disable >/dev/null 2>&1 || true
exit 0
EOF
cat > "$OUT_DIR/luci-post-install.sh" << 'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
rm -rf /tmp/luci-indexcache /tmp/luci-modulecache/* 2>/dev/null || true
[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true
exit 0
EOF
chmod 755 "$OUT_DIR/core-post-install.sh" "$OUT_DIR/core-post-deinstall.sh" "$OUT_DIR/luci-post-install.sh"

echo "[2/4] Building arch-independent LuCI & i18n packages (.apk + .ipk)..."
python3 "$ROOT_DIR/scripts/mkapk.py" \
  --name "luci-app-szudrcom-go" \
  --version "${VERSION}-r${RELEASE}" \
  --arch "noarch" \
  --desc "LuCI app for SZU Dormitory Dr.COM auto login tool" \
  --depend "luci-base" \
  --depend "szudrcom-go" \
  --post-install "$OUT_DIR/luci-post-install.sh" \
  --post-deinstall "$OUT_DIR/luci-post-install.sh" \
  --root "$OUT_DIR/stage-luci" \
  --output "$OUT_DIR/apk/luci-app-szudrcom-go-${VERSION}-r${RELEASE}-noarch.apk"

python3 "$ROOT_DIR/scripts/mkapk.py" \
  --name "luci-i18n-szudrcom-go-zh-cn" \
  --version "${VERSION}-r${RELEASE}" \
  --arch "noarch" \
  --desc "Simplified Chinese translation for luci-app-szudrcom-go" \
  --depend "luci-app-szudrcom-go" \
  --post-install "$OUT_DIR/luci-post-install.sh" \
  --post-deinstall "$OUT_DIR/luci-post-install.sh" \
  --root "$OUT_DIR/stage-i18n" \
  --output "$OUT_DIR/apk/luci-i18n-szudrcom-go-zh-cn-${VERSION}-r${RELEASE}-noarch.apk"

python3 "$ROOT_DIR/scripts/mkipk.py" \
  --name "luci-app-szudrcom-go" \
  --version "${VERSION}-r${RELEASE}" \
  --arch "all" \
  --section "luci" \
  --desc "LuCI app for SZU Dormitory Dr.COM auto login tool" \
  --depend "luci-base" \
  --depend "szudrcom-go" \
  --postinst "$OUT_DIR/luci-post-install.sh" \
  --prerm "$OUT_DIR/luci-post-install.sh" \
  --root "$OUT_DIR/stage-luci" \
  --output "$OUT_DIR/ipk/luci-app-szudrcom-go_${VERSION}-r${RELEASE}_all.ipk"

python3 "$ROOT_DIR/scripts/mkipk.py" \
  --name "luci-i18n-szudrcom-go-zh-cn" \
  --version "${VERSION}-r${RELEASE}" \
  --arch "all" \
  --section "luci" \
  --desc "Simplified Chinese translation for luci-app-szudrcom-go" \
  --depend "luci-app-szudrcom-go" \
  --postinst "$OUT_DIR/luci-post-install.sh" \
  --prerm "$OUT_DIR/luci-post-install.sh" \
  --root "$OUT_DIR/stage-i18n" \
  --output "$OUT_DIR/ipk/luci-i18n-szudrcom-go-zh-cn_${VERSION}-r${RELEASE}_all.ipk"

echo "[3/4] Cross-compiling & packaging szudrcom-go for target architectures..."
for spec in $TARGETS; do
  IFS=':' read -r arch goarch gomips <<< "$spec"
  stage="$OUT_DIR/stage-core-$arch"
  mkdir -p "$stage/usr/bin" "$stage/etc/config" "$stage/etc/init.d"

  echo "  -> Building $arch (linux/$goarch ${gomips:+GOMIPS=$gomips})..."
  (
    cd "$ROOT_DIR"
    if [ -n "$gomips" ]; then
      CGO_ENABLED=0 GOOS=linux GOARCH="$goarch" GOMIPS="$gomips" \
        "$GO_BIN" build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" \
        -o "$stage/usr/bin/szudrcom-go" ./cmd/szudrcom
    else
      CGO_ENABLED=0 GOOS=linux GOARCH="$goarch" \
        "$GO_BIN" build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" \
        -o "$stage/usr/bin/szudrcom-go" ./cmd/szudrcom
    fi
  )
  chmod 755 "$stage/usr/bin/szudrcom-go"
  cp "$ROOT_DIR/openwrt/net/szudrcom-go/files/szudrcom-go.config" "$stage/etc/config/szudrcom-go"
  cp "$ROOT_DIR/openwrt/net/szudrcom-go/files/szudrcom-go.init" "$stage/etc/init.d/szudrcom-go"
  chmod 600 "$stage/etc/config/szudrcom-go"
  chmod 755 "$stage/etc/init.d/szudrcom-go"

  python3 "$ROOT_DIR/scripts/mkapk.py" \
    --name "szudrcom-go" \
    --version "${VERSION}-r${RELEASE}" \
    --arch "$arch" \
    --desc "SZU Dormitory Dr.COM auto login tool" \
    --post-install "$OUT_DIR/core-post-install.sh" \
    --post-deinstall "$OUT_DIR/core-post-deinstall.sh" \
    --root "$stage" \
    --output "$OUT_DIR/apk/szudrcom-go-${VERSION}-r${RELEASE}-${arch}.apk"

  python3 "$ROOT_DIR/scripts/mkipk.py" \
    --name "szudrcom-go" \
    --version "${VERSION}-r${RELEASE}" \
    --arch "$arch" \
    --section "net" \
    --desc "SZU Dormitory Dr.COM auto login tool" \
    --conffile "/etc/config/szudrcom-go" \
    --postinst "$OUT_DIR/core-post-install.sh" \
    --prerm "$OUT_DIR/core-post-deinstall.sh" \
    --root "$stage" \
    --output "$OUT_DIR/ipk/szudrcom-go_${VERSION}-r${RELEASE}_${arch}.ipk"
done

echo "[4/4] Done! Generated packages:"
ls -lh "$OUT_DIR/apk" "$OUT_DIR/ipk"
