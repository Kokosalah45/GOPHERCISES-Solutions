package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const (
	DEFAULT_PROBLEMS_FILE_PATH = ""
	ACCEPTED_FILE_EXTENSION    = "csv"
)

var (
	problemsFilePath = flag.String("problems_path", DEFAULT_PROBLEMS_FILE_PATH, "PROBLEMS FILE PATH MUST BE A CSV FILE")
)

type ProgramFlags struct {
	path string
}

func getProgramFlags() *ProgramFlags {
	flag.Parse()

	if *problemsFilePath == DEFAULT_PROBLEMS_FILE_PATH {
		flag.Usage()
		log.Fatalln("FILE NAME IS NOT PROVIDED")
	}

	return &ProgramFlags{
		path: *problemsFilePath,
	}
}

func gameRunner(ctx context.Context, questionChan <-chan []string) <-chan []int {
	answersCounter := make([]int, 2)
	doneChan := make(chan []int)
	reader := bufio.NewReader(os.Stdin)

	go func() {
		for {
			select {
			case questionStatement := <-questionChan:
				question := questionStatement[0]
				correctAnswer := questionStatement[1]
				fmt.Fprintf(os.Stdout, "%s : ", question)

				input, _, err := reader.ReadLine()

				if err != nil {
					log.Fatalln(err)
				}

				if strings.TrimSpace(string(input)) == strings.TrimSpace(correctAnswer) {
					answersCounter[0]++
				} else {
					answersCounter[1]++
				}
			case <-ctx.Done():
				close(doneChan)
			}
		}

	}()

	return doneChan
}

func main() {

	programFlags := getProgramFlags()

	if !flag.Parsed() {
		log.Fatalln("flags are not parsed")
	}

	filePath := programFlags.path

	fileExtension := strings.Split(filePath, ".")[1]

	if fileExtension != string(ACCEPTED_FILE_EXTENSION) {
		log.Fatalln("FILE MUST BE CSV FILE")
	}

	problemsFile, err := os.Open(filePath)

	if err != nil {
		log.Fatal(err)
	}

	defer problemsFile.Close()

	problemsReader := csv.NewReader(problemsFile)

	problems, err := problemsReader.ReadAll()

	if err != nil {
		log.Fatalln(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)

	defer func() {
		cancel()
	}()

	questionChan := make(chan []string)

	doneChan := gameRunner(ctx, questionChan)

	for _, val := range problems {
		for {
			select {
			case questionChan <- val:
			case answers := <-doneChan:
				fmt.Printf("Correct: %v, Wrong: %v \n", answers[0], answers[1])

			}
		}
	}

}
