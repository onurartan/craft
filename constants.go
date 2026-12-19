package main

import "time"

// GoCommand represents a native go toolchain command.
type GoCommand string

const (
	GoCmdMod      GoCommand = "mod"
	GoCmdBuild    GoCommand = "build"
	GoCmdInstall  GoCommand = "install"
	GoCmdFmt      GoCommand = "fmt"
	GoCmdVet      GoCommand = "vet"
	GoCmdTest     GoCommand = "test"
	GoCmdGet      GoCommand = "get"
	GoCmdList     GoCommand = "list"
	GoCmdClean    GoCommand = "clean"
	GoCmdVersion  GoCommand = "version"
	GoCmdGenerate GoCommand = "generate"
)

// CraftPath represents standardized folder/file names within the .craft ecosystem.
type CraftPath string

const (
	CraftHomeDir       CraftPath = ".craft"
	CraftToolchainsDir CraftPath = "toolchains"
	CraftCacheDir      CraftPath = "cache"
	CraftScriptCache   CraftPath = "script-cache"
	CraftContentHash   CraftPath = ".craft-content-hash"
)

const (
	CraftDocsURL            = "https://craft.trymagic.xyz/docs.html"
	RemoteVersionsCacheFile = "remote_versions.json"
	RemoteVersionsCacheTTL  = 24 * time.Hour
)

// TargetOS represents the operating system target for compilation or toolchain.
type TargetOS string

const (
	OSWindows TargetOS = "windows"
	OSLinux   TargetOS = "linux"
	OSDarwin  TargetOS = "darwin"
)

// TargetArch represents the architecture target for compilation or toolchain.
type TargetArch string

const (
	ArchAmd64 TargetArch = "amd64"
	ArchArm64 TargetArch = "arm64"
)
