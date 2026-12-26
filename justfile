set windows-shell := ["powershell.exe", "-NoLogo", "-NoProfile", "-Command"]

default:
    @just --list

run:
    wails3 task build
    wails3 task run

build:
    bash scripts/build.sh

dist:
    bash scripts/dist.sh

release version mode="--dry-run":
    bash scripts/release.sh {{ version }} {{ mode }}
