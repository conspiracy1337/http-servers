package File

import (
	"GoHTTP/Util"
	"fmt"
	"os"
	"path/filepath"
)

func GetFile(pathArray []string) ([]byte, string, int64, error) {
	var file []byte
	var modified string
	path := filepath.Join(pathArray...)

	file, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("GetFile ReadFile() Error: %v\n", err)
		return nil, "", -1, err
	}

	fileStats, _ := os.Stat(path)
	modified = Util.GetHTTPDate(fileStats.ModTime())
	size := fileStats.Size()

	return file, modified, size, nil
}