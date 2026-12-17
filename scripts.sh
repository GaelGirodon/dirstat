#!/usr/bin/env bash

build() {
  pushd report/
  npm run build
  popd
  go build -ldflags="-s -w" -o dirstat.exe cmd/dirstat.go
}

update() {
  echo "Update Go version"
  go_version="$(go version | grep -oP '(?<=go)\d+\.\d+')"
  sed -i -E "s/go.*/go $go_version/g" go.mod
  echo "Update NPM dependencies"
  pushd report/
  npx --min-release-age 7 npm-check-updates -u -c 3d -t latest
  read -rp "Press Enter to continue..."
  npm install
  npm update --min-release-age 3
  npm audit fix || read -rp "Press Enter to continue anyway..."
  npm run build
  popd
}
