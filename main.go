package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func decodeStrict(input string) error {
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.DisallowUnknownFields()

	var person Person
	if err := decoder.Decode(&person); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return fmt.Errorf("extra JSON value after the first object")
		}
		return fmt.Errorf("checking trailing data: %w", err)
	}
	fmt.Printf("decoded person: name=%q age=%d\n", person.Name, person.Age)
	return nil
}

func showNumberPreservation(input string) error {
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()

	var value map[string]any
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	number, ok := value["accountNumber"].(json.Number)
	if !ok {
		return fmt.Errorf("accountNumber was not decoded as json.Number")
	}
	fmt.Printf("generic number preserved as json.Number: %s\n", number.String())
	return nil
}

func run(label, input string) {
	fmt.Printf("\n[%s]\n", label)
	if err := decodeStrict(input); err != nil {
		fmt.Printf("rejected: %v\n", err)
	}
}

func main() {
	fmt.Println("Go encoding/json decoder lab")
	run("valid object", `{"name":"Ada","age":37}`)
	run("unknown field", `{"name":"Ada","age":37,"role":"admin"}`)
	run("wrong field type", `{"name":"Ada","age":"37"}`)
	run("trailing second value", `{"name":"Ada","age":37} {"name":"Grace","age":42}`)

	fmt.Println("\n[UseNumber]")
	if err := showNumberPreservation(`{"accountNumber":9007199254740993}`); err != nil {
		fmt.Printf("decode error: %v\n", err)
	}
}
