#!/bin/bash
cleanup() {
    popd &>>/dev/null
}
trap cleanup EXIT

pushd flircws &>>/dev/null

rm flircws &>>/dev/null
go build .
if test -e flircws; then
    echo "Build success"
    chmod a+x flircws
    mv flircws ../../../usr/local/bin/
    sudo systemctl restart flircd
else
    echo "Failed to build flircws"
    exit 1
fi
