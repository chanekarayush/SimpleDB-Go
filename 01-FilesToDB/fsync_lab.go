package main

import (
	"fmt"
	"os"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func writeFile(path string, data string, doSync bool) {
	fmt.Println("Opening:", path)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	check(err)

	fmt.Println("Writing data...")
	_, err = f.WriteString(data)
	check(err)

	if doSync {
		fmt.Println("Calling Sync() (fsync)...")
		check(f.Sync())
	} else {
		fmt.Println("Skipping Sync()")
	}

	fmt.Println("Sleeping 10 seconds (KILL ME NOW!)")
	time.Sleep(10 * time.Second)

	fmt.Println("Closing file")
	check(f.Close())

	fmt.Println("Done")
}

func writeWAL(walPath, dataPath string, doSync bool) {
	wal, err := os.OpenFile(walPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	check(err)

	entry := fmt.Sprintf("SET value=%s\n", time.Now())

	fmt.Println("Writing WAL entry:", entry)
	_, err = wal.WriteString(entry)
	check(err)

	if doSync {
		fmt.Println("Syncing WAL")
		check(wal.Sync())
	} else {
		fmt.Println("NOT syncing WAL")
	}

	fmt.Println("Sleeping 10 seconds (KILL ME NOW!)")
	time.Sleep(10 * time.Second)

	fmt.Println("Applying change to data file")
	dataFile, err := os.OpenFile(dataPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	check(err)
	_, err = dataFile.WriteString(entry)
	check(err)
	check(dataFile.Close())

	check(wal.Close())
	fmt.Println("Done")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run fsync_lab.go nosync")
		fmt.Println("  go run fsync_lab.go sync")
		fmt.Println("  go run fsync_lab.go wal-nosync")
		fmt.Println("  go run fsync_lab.go wal-sync")
		return
	}

	mode := os.Args[1]

	switch mode {
	case "nosync":
		writeFile("test.txt", "HELLO WITHOUT FSYNC\n", false)
	case "sync":
		writeFile("test.txt", "HELLO WITH FSYNC\n", true)
	case "wal-nosync":
		writeWAL("wal.log", "data.txt", false)
	case "wal-sync":
		writeWAL("wal.log", "data.txt", true)
	default:
		fmt.Println("Unknown mode")
	}
}

