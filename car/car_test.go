package car_test

import (
	"fmt"
	"log"
	"os/exec"
	"testing"
)

func TestMascot(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Fatalf("exec command: %s\n", err)
	}
	fmt.Println(string(out))

	// if car.BestMascot() != "Go Gopher" {
	// 	t.Fatal("Wrong Mascot :(")
	// }
}
