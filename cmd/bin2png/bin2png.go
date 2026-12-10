package main

import (
	"flag"
	"fmt"
	"image/png"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/stefan-muehlebach/gg/colors"
	"github.com/stefan-muehlebach/mandel"
	"github.com/stefan-muehlebach/mandel/f64"
)

const (
	defPalName      = "Default"
	defPalLength    = -1
	defPalOffset    = 0.0
	defBinDir       = "data"
	defImgDir       = "images"
	defDoGZIP       = false
	binFilePattern  = "*.bin"
	gzipFilePattern = "*.gzip"
	imgFilePattern  = "img%05d.png"
)

var (
	palName        string
	palLength      int
	palOffset      float64
	binDir, imgDir string
	doGZIP         bool
)

func check(err error) {
	if err != nil {
		log.Fatalf(err.Error())
	}
}

func main() {
	var nWorkers int
	var palette colors.Palette
	var field mandel.Field
	var outFile string
	var fh *os.File
	var ok bool

	nWorkers = runtime.NumCPU()

	flag.StringVar(&palName, "palette", defPalName, "palette name")
	flag.IntVar(&palLength, "palLength", defPalLength,
		"palette length (default: equal to max iterations)")
	flag.Float64Var(&palOffset, "palOffset", defPalOffset,
		"offset (in %) of the first color of the palette")
	flag.StringVar(&binDir, "bindir", defBinDir, "input directory with binary files")
	flag.StringVar(&imgDir, "imgdir", defImgDir, "output directory for images")
	flag.IntVar(&nWorkers, "workers", 4, "number of go routines")
	flag.BoolVar(&doGZIP, "gzip", defDoGZIP, "compress the binary data using GZIP")
	flag.Parse()

	fmt.Printf("palette name    : %s\n", palName)
	fmt.Printf("palette length  : %d\n", palLength)
	fmt.Printf("palette offset  : %.1f%%\n", palOffset)
	fmt.Printf("input dir       : %s\n", binDir)
	fmt.Printf("compress files  : %v\n", doGZIP)
	fmt.Printf("output dir      : %s\n", imgDir)
	fmt.Printf("#workers        : %d\n", nWorkers)

	os.Mkdir(imgDir, 0755)
	fileSystem := os.DirFS(".")
	field = f64.NewField(1, 1, mandel.Samp1x1)
	palette, ok = mandel.PalMap[palName]
	if !ok {
		log.Fatalf("couldn't find palette '%s'", palName)
	}
	field.SetPalLen(palLength)
	field.AddPalette(palette)

	fileNamePattern := binDir
	if doGZIP {
		fileNamePattern = filepath.Join(fileNamePattern, gzipFilePattern)
	} else {
		fileNamePattern = filepath.Join(fileNamePattern, binFilePattern)
	}
	fileList, err := fs.Glob(fileSystem, fileNamePattern)
	if err != nil {
		log.Fatalf("no files match the pattern '%s': %v", fileNamePattern, err)
	}

	for i, path := range fileList {
		log.Printf("[%03d] processing file '%s'", i, path)
		if doGZIP {
			err = field.ReadGZIP(path)
			if err != nil {
				log.Fatalf("WalkDir[2]: %v", err)
			}
		} else {
			err = field.Read(path)
			if err != nil {
				log.Fatalf("WalkDir[2]: %v", err)
			}
		}
		field.AdjPalette()
		outFile = fmt.Sprintf(imgFilePattern, i)
		fh, err = os.Create(filepath.Join(imgDir, outFile))
		if err != nil {
			log.Fatalf("WalkDir[3]: %v", err)
		}
		png.Encode(fh, field)
		fh.Close()
	}
}
