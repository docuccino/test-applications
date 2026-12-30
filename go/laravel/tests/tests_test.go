package tests

import (
	"os"
	"regexp"
	"testing"
)

func TestNothingComesFromYourOwnEnv(t *testing.T) {
	example, err := os.ReadFile("../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`(?m)^([A-Z_]+)=`).FindAllStringSubmatch(string(example), -1)
	if len(names) < 10 {
		t.Fatalf("only %d names were found in .env.example", len(names))
	}
	for _, name := range names {
		if _, set := Env[name[1]]; !set {
			t.Errorf("%s is in .env.example but not in Env of tests/tests.go. Give it a value there, so that your .env cannot change the recording.", name[1])
		}
	}
}
