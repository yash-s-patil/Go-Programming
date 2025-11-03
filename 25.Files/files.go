package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	f, err := os.Open("/Users/yash.patil@clearroute.io/Documents/Development/Golang Full Course/25.Files/example.txt")
	if err != nil {
		// log the error
		panic(err)
	}
	defer f.Close()
	fileInfo, err := f.Stat()
	if err != nil {
		// log the error
		panic(err)
	}
	fmt.Println("file name:", fileInfo.Name())
	fmt.Println("file or folder:", fileInfo.IsDir())
	fmt.Println("file size:(in bytes)", fileInfo.Size())
	fmt.Println("file mode:", fileInfo.Mode())
	fmt.Println("file modified at:", fileInfo.ModTime())

	// read file content
	buf := make([]byte, fileInfo.Size())
	d, err := f.Read(buf)
	if err != nil {
		panic(err)
	}
	for i := 0; i < len(buf); i++ {
		println("data", d, string(buf[i]))
	}
	fmt.Println("data", d, buf)

	// read file content - simple way (if small file)
	data, err := os.ReadFile("/Users/yash.patil@clearroute.io/Documents/Development/Golang Full Course/25.Files/example.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))

	// read folders
	dir, err := os.Open(".")
	if err != nil {
		panic(err)
	}
	defer dir.Close()
	fileInfos, err := dir.ReadDir(-1)
	for _, fi := range fileInfos {
		fmt.Println(fi.Name(), fi.IsDir())
	}

	// create a file
	file1, err := os.Create("/Users/yash.patil@clearroute.io/Documents/Development/Golang Full Course/25.Files/example2.txt")
	if err != nil {
		panic(err)
	}
	defer file1.Close()
	file1.WriteString("File created success")
	file1.WriteString("Line Appended")

	bytes := []byte("Hello Golang")
	file1.Write(bytes)

	// stream way -> data from one file to other
	sourceFile, err := os.Open("/Users/yash.patil@clearroute.io/Documents/Development/Golang Full Course/25.Files/example.txt")
	if err != nil {
		panic(err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create("/Users/yash.patil@clearroute.io/Documents/Development/Golang Full Course/25.Files/example2.txt")
	if err != nil {
		panic(err)
	}
	defer destFile.Close()

	reader := bufio.NewReader(sourceFile)
	writer := bufio.NewWriter(destFile)
	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err.Error() != "EOF" {
				panic(err)
			}
			break
		}
		e := writer.WriteByte(b)
		if e != nil {
			panic(e)
		}
	}
	writer.Flush()
	fmt.Println("written to new file successfully")

	// delete a file
	err1 := os.Remove("/Users/yash.patil@clearroute.io/Documents/Development/Golang Full Course/25.Files/example2.txt")
	if err1 != nil {
		panic(err)
	}
	fmt.Println("file deleted successfully")
}
