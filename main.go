package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/nxadm/tail"
	"github.com/sashko/go-uinput"
)

var arecord *exec.Cmd
var capStart time.Time
var castStart time.Time
var keyboard uinput.Keyboard

func startCapture() {
	if arecord == nil {
		arecord = exec.Command("/usr/bin/arecord", "-fU8", "/tmp/rec.wav")
		if err := arecord.Start(); err != nil {
			log.Fatal(err)
		}
		capStart = time.Now()
		fmt.Printf("Start Capture\n")
	}
}

func stopCapture() {
	if arecord != nil {
		fmt.Printf("Stop Capture .... ")
		err := arecord.Process.Kill()
		if err != nil {
			log.Fatal(err)
		}
		arecord = nil
		fmt.Printf("Done\n")
	}
}

func doKeyPress(key uint16) {
	//	log.Debugf("Vk Press %d", key)
	keyboard.KeyPress(key)
}

func sendKeyPress(s string) {
	raddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:3053")
	if err != nil {
		log.Fatal(err)
	}
	c, err := net.DialUDP("udp", nil, raddr)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	if _, err := c.Write([]byte(s)); err != nil {
		log.Fatal(err)
	}
}

func cast() {
	castStart = time.Now()
	fmt.Printf("Cast\n")
	sendKeyPress("Cast")
	// doKeyPress(uinput.KeyBackslash)
}

func catch() {
	fmt.Printf("Catch\n")
	sendKeyPress("Catch")
	// doKeyPress(uinput.KeyBackslash)
}

func monitorAudio() {
	loudVal := 40
	th := os.Getenv("THRESHOLD")
	if len(th) > 0 {
		int1, err := strconv.ParseInt(th, 6, 12)
		if err == nil {
			loudVal = int(int1)
		}
	}
	fmt.Printf("Using %d for loud threshold", loudVal)
	fmt.Printf("waiting 5 sec\n")
	fmt.Printf("ensure keyboard focus is on Wow\n")
	time.Sleep(5 * time.Second)
	fmt.Printf("starting\n")
	startCapture()
	cast()
	deaf := false
	loudCount := 0
	t, _ := tail.TailFile("/tmp/rec.wav", tail.Config{Follow: true, ReOpen: true})
	for {
		q := 0
		fmt.Printf("Main Loop\n")
		for line := range t.Lines {
			q += 1
			deaf = false
			if time.Since(castStart) < (time.Second * 3) {
				deaf = true
			}
			if time.Since(capStart) > (time.Second * 40) {
				// Reset
				fmt.Printf("40 second reset\n")
				stopCapture()
				cast()
				startCapture()
			}
			if !deaf {
				total := 0
				for _, b := range line.Text {
					a := int(int8(b)) + 3
					// if q < 2 {
					// 	fmt.Printf("%d ", a)
					// }
					if a < 0 {
						total -= a
						//a = a * -1
					} else {
						total += a
					}
				}
				vol := total / len(line.Text)
				if vol > loudVal {
					loudCount += 1
					fmt.Printf("%v Loud\n", vol)
				} else {
					loudCount = 0
					//	fmt.Printf("%v Quiet\n", vol)
				}
			}
			if loudCount > 2 {
				fmt.Printf("FISH\n")
				catch()
				stopCapture()
				loudCount = 0
				time.Sleep(1 * time.Second)
				startCapture()
				cast()

			}
			// q += 1
		}
		if q == 0 {
			time.Sleep(time.Millisecond * 10)
		}

	}

}

func keypress() {
	var err error
	keyboard, err = uinput.CreateKeyboard()
	if err != nil {
		log.Fatal(err)
	}

	// for n := range 60 {
	// 	q := n + 85
	// 	// if n == 58 {
	// 	// 	continue
	// 	// }
	// 	time.Sleep(time.Millisecond * 100)
	// 	doKeyPress(uint16(q))
	// 	time.Sleep(time.Millisecond * 100)
	// 	fmt.Printf(" %d\n", n)
	// 	doKeyPress(uinput.Key102Nd)

	// }
	// if err == nil {
	// 	return
	// }
	pc, err := net.ListenPacket("udp", "127.0.0.1:3053")
	if err != nil {
		log.Fatal(err)
	}
	defer pc.Close()

	for {
		buf := make([]byte, 1024)
		n, _, err := pc.ReadFrom(buf)
		if err != nil {
			log.Println("read:", err)
			continue
		}
		fmt.Printf("read: %d  %s\n", n, string(buf[:n]))
		doKeyPress(uinput.Key102Nd)
	}

}

func main() {
	argsWithoutProg := os.Args[1:]

	if len(argsWithoutProg) > 0 {
		keypress()
	} else {
		monitorAudio()
	}
}
