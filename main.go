package main

import (
	"crypto/md5"
	"debug/pe"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
)

func (a *Application) checkCmdFlags() {

	errSlice := []string{}

	if *a.FileName == "" {
		errSlice = append(errSlice, fmt.Sprintf("%s: provided an invalid file path\n", os.Args[0]))
	}

	if len(errSlice) != 0 {

		for _, errString := range errSlice {
			fmt.Println(errString)
		}

		flag.Usage()

		os.Exit(-1)

	}

}

// not working
func (a *Application) printDLLs() {

	dlls, err := a.FileHandler.ImportedLibraries()

	if err != nil {
		a.infoLogger.Fatalln(err.Error())
	}

	fmt.Printf("Imported DLLs:\t\t%v\n", dlls)

}

func (a *Application) printMachine() {

	machineVal := a.FileHandler.Machine

	var machineString string

	if machineVal == pe.IMAGE_FILE_MACHINE_AMD64 {
		machineString = "x86_64"
	} else if machineVal == pe.IMAGE_FILE_MACHINE_I386 {
		machineString = "x86"
	}

	fmt.Printf("Machine Type:\t\t%s\n", machineString)
}

func (a *Application) printMD5Hash() {

	fileBytes, err := os.ReadFile(*a.FileName)

	if err != nil {
		a.infoLogger.Fatalln(err.Error())
	}

	digest := md5.Sum(fileBytes)

	hashString := hex.EncodeToString(digest[:])

	fmt.Printf("MD5 Checksum:\t\t%s\n", hashString)

}

func (a *Application) printName() {
	fmt.Printf("File Name:\t\t%s\n", a.File.Name())
}

func (a *Application) printSize() {

	fileStat, err := a.File.Stat()

	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to retrieve file stat")
		os.Exit(0)
	}

	a.FileStat = fileStat

	fmt.Printf("File Size:\t\t%d bytes\n", fileStat.Size())
}

func (a *Application) printCreationTime() {

	lastModification := a.FileStat.ModTime()

	fmt.Printf("Last modification: \t%s\n", lastModification.Local().String())

}

func main() {

	app := Application{}

	app.FileName = flag.String("f", "", "file to analyze")
	app.FlagMachine = flag.Bool("m", false, "print machine type of the file")
	app.FlagDLLs = flag.Bool("d", false, "print imported dlls")

	flag.Usage = func() {

		fmt.Printf("Usage of %s:\n", os.Args[0])

		flag.PrintDefaults()

	}

	flag.Parse()

	app.checkCmdFlags()

	app.infoLogger = log.New(os.Stdout, "[INFO]\t", log.Ldate|log.Lshortfile|log.LUTC)

	targetFile, err := os.Open(*app.FileName)

	app.File = targetFile

	if err != nil {
		app.infoLogger.Fatalln(err.Error())
	}

	pefile, err := pe.NewFile(targetFile)

	app.FileHandler = pefile

	if err != nil {
		app.infoLogger.Fatalln(err.Error())
	}

	fmt.Print("====== PEanut ======\n\n")

	app.printName()
	app.printMachine()
	app.printSize()
	app.printCreationTime()
	app.printMD5Hash()
	app.printDLLs()

}
