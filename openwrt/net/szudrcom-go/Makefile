# SPDX-License-Identifier: GPL-3.0-only
#
# SZU Dormitory Dr.COM auto login tool (OpenWrt/ImmortalWrt package)

include $(TOPDIR)/rules.mk

PKG_NAME:=szudrcom-go
PKG_VERSION:=1.0.0
PKG_RELEASE:=2

PKG_LICENSE:=GPL-3.0-only
PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=1
PKG_BUILD_FLAGS:=no-mips16

GO_PKG:=github.com/RUSHHE/szudrcom-go
GO_PKG_BUILD_PKG:=github.com/RUSHHE/szudrcom-go/cmd/szudrcom/

include $(INCLUDE_DIR)/package.mk
include ../../lang/golang/golang-package.mk

define Package/szudrcom-go
  SECTION:=net
  CATEGORY:=Network
  SUBMENU:=Campus Network
  TITLE:=SZU Dormitory Dr.COM auto login tool
  URL:=https://github.com/RUSHHE/szudrcom-go
  DEPENDS:=$(GO_ARCH_DEPENDS)
endef

define Package/szudrcom-go/description
  Shenzhen University (SZU) dormitory Dr.COM campus network auto-login
  and keepalive daemon written in Go, modeled after BitSrunLoginGo.
endef

define Package/szudrcom-go/conffiles
/etc/config/szudrcom-go
endef

define Package/szudrcom-go/install
	$(call GoPackage/Package/Install/Bin,$(PKG_INSTALL_DIR))

	$(INSTALL_DIR) $(1)/usr/bin
	$(INSTALL_BIN) $(PKG_INSTALL_DIR)/usr/bin/szudrcom $(1)/usr/bin/szudrcom-go

	$(INSTALL_DIR) $(1)/etc/config $(1)/etc/init.d
	$(INSTALL_CONF) $(CURDIR)/files/szudrcom-go.config $(1)/etc/config/szudrcom-go
	$(INSTALL_BIN) $(CURDIR)/files/szudrcom-go.init $(1)/etc/init.d/szudrcom-go
endef

$(eval $(call GoBinPackage,szudrcom-go))
$(eval $(call BuildPackage,szudrcom-go))
