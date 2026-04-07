# Maintainer: Basecamp <omarchy@basecamp.com>
pkgname=omarchy-sync
pkgver=0.1.0
pkgrel=1
pkgdesc="Sync Omarchy desktop configuration across machines"
arch=('x86_64' 'aarch64')
url="https://github.com/basecamp/omarchy-sync"
license=('MIT')
depends=('git')
makedepends=('go')
source=("${pkgname}-${pkgver}.tar.gz::https://github.com/basecamp/omarchy-sync/archive/refs/tags/v${pkgver}.tar.gz")
sha256sums=('SKIP')

build() {
  cd "${pkgname}-${pkgver}"
  go build -ldflags "-X github.com/basecamp/omarchy-sync/cmd.Version=${pkgver}" -o omarchy-sync .
}

package() {
  cd "${pkgname}-${pkgver}"
  install -Dm755 omarchy-sync "${pkgdir}/usr/bin/omarchy-sync"
  install -Dm644 internal/service/omarchy-sync.service "${pkgdir}/usr/lib/systemd/user/omarchy-sync.service"
}
