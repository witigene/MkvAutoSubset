#!/usr/bin/env sh
set -eu

convert_arch() {
  case "$1" in
    amd64)
      echo "x86_64"
      ;;
    arm64)
      echo "aarch64"
      ;;
    *)
      echo "$1"
      ;;
  esac
}

echo "Initializing build..."
rm -rf /dist/*
mkdir -p /dist /tmp/work

# Use mounted local fork workspace (/src) when available; fallback to upstream next.zip
if [ -d "/src/mkvtool" ] && [ -d "/src/mkvlib" ]; then
  echo "Using local source from /src..."
  cp -r /src/. /tmp/work/
else
  echo "Downloading source archive..."
  wget -q -O /tmp/src.zip https://github.com/witigene/MkvAutoSubset/archive/refs/heads/next.zip
  unzip -q -o -d /tmp/work_zip /tmp/src.zip
  rm -f /tmp/src.zip
  cp -r /tmp/work_zip/*/. /tmp/work/
fi

export CGO_ENABLED=1

cd /tmp/work/mkvtool
go mod tidy

ARCH_LIST="amd64 arm64"
OS_LIST="windows linux darwin"

for ARCH in $ARCH_LIST; do
  for OS in $OS_LIST; do
    export GOOS="$OS"
    export GOARCH="$ARCH"

    ZIG_TARGET="$(convert_arch "$ARCH")-$OS"
    OUT_OS="$OS"

    if [ "$OS" = "darwin" ]; then
      OUT_OS="osx"
      ZIG_TARGET="$(convert_arch "$ARCH")-macos"
      export CC="o64-clang"
    else
      export CC="zig cc -target $ZIG_TARGET"
    fi

    export CGO_CFLAGS="-O3 -I/deps/$ZIG_TARGET/include -DHB_EXPERIMENTAL_API"
    export CGO_LDFLAGS="-L/deps/$ZIG_TARGET/lib -lstdc++ -lfribidi -lzlib -lfreetype -lpng -lharfbuzz -lharfbuzz-subset -lass"

    OUTFILE="/dist/mkvtool-$OUT_OS-$GOARCH"
    if [ "$OS" = "windows" ]; then
      OUTFILE="$OUTFILE.exe"
    fi

    echo "Building CLI $OUT_OS-$ARCH -> $OUTFILE ..."
    go build -ldflags "-s -w" -o "$OUTFILE"
  done
done

# Build Windows amd64 mkvlib.so for Windows GUI (statically linked via Zig, no external MinGW DLLs)
echo "Building Windows amd64 mkvlib.so..."
cd /tmp/work/mkvlib
go mod tidy
cd /tmp/work/mkvlib/sdk
export GOOS="windows"
export GOARCH="amd64"
export CC="zig cc -target x86_64-windows"
export CGO_CFLAGS="-O3 -I/deps/x86_64-windows/include -DHB_EXPERIMENTAL_API"
export CGO_LDFLAGS="-L/deps/x86_64-windows/lib -lstdc++ -lfribidi -lzlib -lfreetype -lpng -lharfbuzz -lharfbuzz-subset -lass"
go build -ldflags "-s -w" -buildmode=c-shared -o /dist/mkvlib-windows-amd64.so
rm -f /dist/mkvlib-windows-amd64.h

echo "Packaging mkvtool-next.zip (CLI bundle)..."
cd /dist
zip -q /dist/mkvtool-next.zip \
  mkvtool-windows-amd64.exe \
  mkvtool-windows-arm64.exe \
  mkvtool-linux-amd64 \
  mkvtool-linux-arm64 \
  mkvtool-osx-amd64 \
  mkvtool-osx-arm64

ls -lh /dist
echo "All core builds completed."
