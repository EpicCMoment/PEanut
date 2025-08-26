package main

import (
	"debug/pe"
	"io/fs"
	"log"
	"os"
)

type Application struct {
	FileHandler        *pe.File
	File               *os.File
	FileStat           fs.FileInfo
	FileName           *string
	FileSize           uint32
	FileTimeDateStamp  uint32
	FileChecksum       uint32
	FlagMachine        *bool
	FlagDLLs           *bool
	FlagOptionalHeader *bool

	infoLogger *log.Logger
}
