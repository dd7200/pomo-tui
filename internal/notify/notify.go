package notify

import (
	"fmt"
	"os/exec"
)

func Send(title, body string) {
	fmt.Print("\a")
	cmd := exec.Command("cmux", "notify", "--title", title, "--body", body)
	_ = cmd.Start()
}

func PhaseComplete(phase string) {
	switch phase {
	case "FOCUS":
		Send("Pomo", "Focus session complete! Time for a break.")
	case "BREAK":
		Send("Pomo", "Break over! Ready to focus.")
	case "LONG BREAK":
		Send("Pomo", "Long break over! New cycle starting.")
	}
}
