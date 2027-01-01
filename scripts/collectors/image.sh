#!/bin/sh
# Prints the collector image that the install commands use.
cd "$(dirname "$0")/../.." || exit 1
version=$(sed -n 's/^\tcollectorVersion = "\(.*\)"/\1/p' pkg/collectorfleet/install.go)
sed -n "s/^\tcollectorImage = \"\(.*\)\" + collectorVersion + \"\(.*\)\"/\1$version\2/p" pkg/collectorfleet/install.go
