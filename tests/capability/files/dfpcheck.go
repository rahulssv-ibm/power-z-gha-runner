// dfpcheck reports whether this Linux machine has hardware decimal floating point
// support on IBM Power (ppc64le) or IBM Z (s390x), as reported by the kernel.
//
//	go run dfpcheck.go
//
// Exit status 0 means yes (PASS). Exit status 1 means no or unsupported (FAIL).
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strings"
)

const (
	atHWCAP             = 16         // AT_HWCAP in the ELF auxiliary vector
	ppcFeatureHasDFP    = 0x00000400 // PPC_FEATURE_HAS_DFP in AT_HWCAP (Power)
	s390FeatureHasDFP   = 0x00000040 // HWCAP_S390_DFP in AT_HWCAP (IBM Z / s390x)
)

func main() {
	fmt.Printf("Go: %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)

	if runtime.GOOS != "linux" {
		fmt.Printf("FAIL: OS is %s, expected linux\n", runtime.GOOS)
		os.Exit(1)
	}

	var byteOrder binary.ByteOrder
	var dfpMask uint64
	var featureName string

	switch runtime.GOARCH {
	case "ppc64le":
		byteOrder = binary.LittleEndian
		dfpMask = ppcFeatureHasDFP
		featureName = "PPC_FEATURE_HAS_DFP (0x400)"
		printCpuinfo([]string{"cpu", "model", "machine", "platform"})
	case "s390x":
		byteOrder = binary.BigEndian
		dfpMask = s390FeatureHasDFP
		featureName = "HWCAP_S390_DFP (0x40)"
		printCpuinfo([]string{"vendor_id", "processor", "version", "machine", "features"})
	default:
		fmt.Printf("FAIL: architecture %s is not supported for IBM hardware DFP check (expected ppc64le or s390x)\n", runtime.GOARCH)
		os.Exit(1)
	}

	b, err := os.ReadFile("/proc/self/auxv")
	if err != nil {
		fmt.Println("FAIL: reading /proc/self/auxv:", err)
		os.Exit(1)
	}

	var hwcap uint64
	found := false
	for i := 0; i+16 <= len(b); i += 16 {
		tag := byteOrder.Uint64(b[i:])
		if tag == atHWCAP {
			hwcap = byteOrder.Uint64(b[i+8:])
			found = true
			break
		}
	}

	if !found {
		fmt.Println("FAIL: AT_HWCAP (16) entry not found in /proc/self/auxv")
		os.Exit(1)
	}

	fmt.Printf("AT_HWCAP: %#x\n", hwcap)

	if hwcap&dfpMask == 0 {
		fmt.Printf("FAIL: no hardware decimal floating point (%s not set in AT_HWCAP)\n", featureName)
		os.Exit(1)
	}

	fmt.Printf("PASS: hardware decimal floating point is available (%s is active)\n", featureName)
}

func printCpuinfo(keys []string) {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return
	}
	defer f.Close()

	keyMap := make(map[string]bool)
	for _, k := range keys {
		keyMap[k] = true
	}

	seen := make(map[string]bool)
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		k, _, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if keyMap[k] && !seen[k] {
			seen[k] = true
			fmt.Println(line)
		}
	}
}
