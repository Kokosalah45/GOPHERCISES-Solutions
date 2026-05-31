package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {

	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	bufReaderWriter := bufio.NewReadWriter(reader, writer)

	for {

		input, _, err := bufReaderWriter.ReadLine()

		if err != nil {
			log.Fatalln(err)
		}

		in := fmt.Sprintln(string(input))

		bufReaderWriter.WriteString(in)
		bufReaderWriter.Flush()
	}
}
