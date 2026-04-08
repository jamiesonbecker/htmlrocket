package main

import (
	"encoding/json"
	"fmt"
	"os"
	// import yaml package
)

// set global variables for all ansi colors and reset
var (
	Reset    = "\033[0m"
	Red      = "\033[31m"
	RedBG    = "\033[41;37;1m"
	Blue     = "\033[34m"
	BlueBG   = "\033[44;37;1m"
	Green    = "\033[32m"
	GreenBG  = "\033[42;37;1m"
	Orange   = "\033[33m"
	OrangeBG = "\033[43;37;1m"
	Purple   = "\033[35m"
	PurpleBG = "\033[45;37;1m"
	Cyan     = "\033[36m"
	CyanBG   = "\033[46;37;1m"
	Gray     = "\033[37m"
	GrayBG   = "\033[47;30;1m"

	isTerminal = DetectIfTerminal()
)

func DetectIfTerminal() bool {

	// detect if the output is a terminal
	// if not, don't use colors

	isTerminal := false
	if fileInfo, _ := os.Stdout.Stat(); (fileInfo.Mode() & os.ModeCharDevice) != 0 {
		isTerminal = true
	}

	if !isTerminal {
		Reset = ""
		Red = ""
		RedBG = ""
		Blue = ""
		BlueBG = ""
		Green = ""
		GreenBG = ""
		Orange = ""
		OrangeBG = ""
		Purple = ""
		PurpleBG = ""
		Cyan = ""
		CyanBG = ""
		Gray = ""
		GrayBG = ""
	}

	return isTerminal
}

// pretty print using color-coded output of interface{} to json
func PrettyPrint(jsonName string, js interface{}) {
	fmt.Println(BlueBG + jsonName + ":" + Reset)
	jsonBytes, err := json.MarshalIndent(js, "", "  ")
	if err != nil {
		// color coded Red error message
		fmt.Println(RedBG + "Error: " + Reset + err.Error())
	}
	// color coded json output
	fmt.Println(Blue + string(jsonBytes) + Reset)
	fmt.Println()
}

func PrettyPrintArray(arrayName string, array []string) {
	// use colors to print the array
	fmt.Println(BlueBG + arrayName + ":" + Reset)
	for _, a := range array {
		fmt.Println("  " + Blue + a + Reset)
	}
	fmt.Println()
}

func PrettyPrintMap(mapName string, m map[string]string) {
	// use colors to print the map
	fmt.Println(GreenBG + mapName + ":" + Reset)
	for k, v := range m {
		fmt.Println("  " + Green + k + Reset + ": " + v)
	}
	fmt.Println()
}

func PrettyPrintMapOfMaps(mapName string, m map[string]map[string]string) {
	// use colors to print the map
	fmt.Println(OrangeBG + mapName + ":" + Reset)
	for k, v := range m {
		fmt.Println("  " + Orange + k + Reset + ":")
		for k2, v2 := range v {
			fmt.Println("    " + Orange + k2 + Reset + ": " + v2)
		}
	}
	fmt.Println()
}
