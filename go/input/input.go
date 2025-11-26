package input

import (
	"errors"
	"fmt"
	"os"
)

func OpenFile(filename string) (*os.File, func()) {
	stat, err := os.Stat(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			panic(fmt.Sprintf("File '%s' does not exist.", filename))
		} else {
			panic(fmt.Sprintf("Error: %v.", err))
		}
	}

	if stat.IsDir() {
		panic(fmt.Sprintf("'%s' is a directory.", filename))
	}

	file, err := os.Open(filename)
	if err != nil {
		panic(fmt.Sprintf("Error opening %s!", filename))
	}

	closeFn := func() {
		err := file.Close()
		if err != nil {
			panic("Failed to close file!")
		}
	}

	return file, closeFn
}
