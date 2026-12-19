package main

import "github.com/stubbedev/php-parser-go/internal/genfile"

const (
	phpstanRepo    = "phpstan/phpstan-src"
	phpstanVersion = "2.4.0"
	phpstanSHA256  = "984f3458ba8ae5c0af75fab49ae37936cb57fbcd18efb5eefedbae2563a2e473"
	phpstanLicense = "MIT"
	stormRepo      = "JetBrains/phpstorm-stubs"
	stormVersion   = "v2026.3.1"
	stormSHA256    = "bc314b51f35ac93d741d2d6ab076514554a2a53462f67eb7b02955f1171d1762"
	stormLicense   = "Apache-2.0"
)

var (
	phpstan = genfile.Archive{Repo: phpstanRepo, Version: phpstanVersion, SHA256: phpstanSHA256, License: phpstanLicense}
	storm   = genfile.Archive{Repo: stormRepo, Version: stormVersion, SHA256: stormSHA256, License: stormLicense}
)
