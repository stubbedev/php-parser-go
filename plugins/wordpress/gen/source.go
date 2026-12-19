package main

import (
	"context"
	"slices"

	"github.com/stubbedev/php-parser-go/internal/genfile"
)

const (
	wordpressRepo      = "php-stubs/wordpress-stubs"
	wordpressVersion   = "v7.2.0"
	wordpressSHA256    = "d3db83a1607da175d16307bdaa20c1ee1ccede170fd0dc83f3c7083e4040822d"
	woocommerceRepo    = "php-stubs/woocommerce-stubs"
	woocommerceVersion = "v11.4.1"
	woocommerceSHA256  = "4d4aec086e6ead91da288875b95070d39d94914f82fd52d5e9243098e0f4f05a"
	wpcliRepo          = "php-stubs/wp-cli-stubs"
	wpcliVersion       = "v3.0.0"
	wpcliSHA256        = "1007dd6e06a386c056c762640d68d2b7ef77e58fccca37689df62f1c0a57d2a8"
	extensionRepo      = "szepeviktor/phpstan-wordpress"
	extensionVersion   = "v2.0.3"
	extensionSHA256    = "8b67719421134e74774c9360b905161c64ec34776cf335275e5f1e5132b03d7c"
	mitLicense         = "MIT"
	wordpressStubs     = "wordpress-stubs.php"
	woocommerceStubs   = "woocommerce-stubs.php"
	woocommercePackage = "woocommerce-packages-stubs.php"
	wpcliStubs         = "wp-cli-stubs.php"
	wpcliCommands      = "wp-cli-commands-stubs.php"
	wpcliI18n          = "wp-cli-i18n-stubs.php"
	wpcliTools         = "wp-cli-tools-stubs.php"
	bootstrapFile      = "bootstrap.php"
	extensionConfig    = "extension.neon"
)

type source struct {
	genfile.Archive
	files []string
}

var (
	wordpress   = source{genfile.Archive{Repo: wordpressRepo, Version: wordpressVersion, SHA256: wordpressSHA256, License: mitLicense}, []string{wordpressStubs}}
	woocommerce = source{genfile.Archive{Repo: woocommerceRepo, Version: woocommerceVersion, SHA256: woocommerceSHA256, License: mitLicense}, []string{woocommerceStubs, woocommercePackage}}
	wpcli       = source{genfile.Archive{Repo: wpcliRepo, Version: wpcliVersion, SHA256: wpcliSHA256, License: mitLicense}, []string{wpcliStubs, wpcliCommands, wpcliI18n, wpcliTools}}
	extension   = source{genfile.Archive{Repo: extensionRepo, Version: extensionVersion, SHA256: extensionSHA256, License: mitLicense}, []string{bootstrapFile, extensionConfig}}
)

func (s source) load(ctx context.Context, cacheDir string) (genfile.Files, error) {
	files, err := s.Load(ctx, cacheDir, func(name string) bool { return name == genfile.LicenseFile || slices.Contains(s.files, name) })
	if err != nil {
		return nil, err
	}
	for _, name := range append([]string{genfile.LicenseFile}, s.files...) {
		if _, ok := files[name]; !ok {
			return nil, s.Missing(name)
		}
	}
	return files, nil
}
