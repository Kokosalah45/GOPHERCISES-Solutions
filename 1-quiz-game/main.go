package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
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
	programFlags := new(ProgramFlags)
	programFlags.path = *problemsFilePath
	return programFlags
}

func main() {

	programFlags := getProgramFlags()

	if !flag.Parsed() {
		log.Fatalln("flags are not parsed")
	}

	filePath := programFlags.path

	if filePath == DEFAULT_PROBLEMS_FILE_PATH {
		log.Fatalln("FILE NAME IS NOT PROVIDED")
	}

	fileExtension := strings.Split(programFlags.path, ".")[1]

	if fileExtension != string(ACCEPTED_FILE_EXTENSION) {
		log.Fatalln("FILE MUST BE CSV FILE")
	}

	problemsFile, err := os.Open(programFlags.path)

	if err != nil {
		log.Fatal(err)
	}

	defer problemsFile.Close()

	problemsReader := csv.NewReader(problemsFile)
	reader := bufio.NewReader(os.Stdin)

	problems, err := problemsReader.ReadAll()

	if err != nil {
		log.Fatalln(err)
	}

	answersCounter := make([]int, 2)

	for _, val := range problems {

		question := val[0]
		correctAnswer := val[1]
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

	}

	fmt.Printf("Correct: %v, Wrong: %v \n", answersCounter[0], answersCounter[1])
}
