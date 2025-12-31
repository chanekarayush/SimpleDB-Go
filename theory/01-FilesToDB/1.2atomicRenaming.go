/*

┌───🬼  create   ┌───🬼   ┌───🬼  rename   ┌───🬼
| 1 │ ────────→ | 1 │ + | 2 │ ────────→ | 2 │
└───┘           └───┘   └───┘           └───┘
 old             old     temp            new 

To avoid updating data in-place, we need to write a new chunk of data and switch to it atomically. 
The “switch” operation is just rename() in the filesystem, it’s specifically designed to make atomic files possible.

Types of atomicity
“Atomicity” means different things in different contexts. There are at least 2 kinds atomicity:

Power-loss atomic: Will a reader observe a bad state after a crash?
Readers-writer atomic: Will a reader observe a bad state with a concurrent writer?
SaveData1 fails both atomicities; a reader can observe an empty file with or without a crash.

SaveData2 is readers-writer atomic, but NOT power-loss atomic. 
*/
package main

import (
	"fmt"
	"time"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("Welcome to goDB")

	cwd, _ := os.Getwd()
	fmt.Println("Working directory:", cwd)
	text := "In a whimsical universe, Ayush found himself adopted by a pod of playful dolphins. Growing up with these lively marine companions, Ayush became a sea-loving enthusiast. He rode the waves, danced with the dolphins, and learned their language of clicks and whistles.As the tides of time rolled on, Ayush, now a sprightly 87 (because dolphins make everything more fun), decided to rejoin the human world. Bursting with oceanic zeal, he brought his love for the sea to humanity. In an unexpected twist, Ayush started a YouTube channel and uploads videos sometimes."

	err := SaveData2("./testdb", []byte(text))
	if err != nil {
		fmt.Println(err)
		return
	}


	fmt.Println("Completed!")
}

func SaveData2(path string, data []byte) error {
	//tmpDir := filepath.Join("./tmp/")

	tmp := filepath.Join("./tmp/", fmt.Sprintf("%s-%d", path[2:], randomInt()))
	fp, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0664)

	if err != nil{
		return err
	}
	fmt.Println("Okay we atleast opened the file!!")
	
	defer func(){
		// discard tmp file if it still exists.
		fp.Close() // not expected to fail 

		if err != nil{
			os.Remove(tmp)
		}
	}()

	if _, err = fp.Write(data); err != nil{
		return err // save to tmp file 
	}

	fmt.Println("Data Written!")

	if err = fp.Sync(); err != nil {
		return err // fsync
	}

	if err = fp.Close(); err != nil {
		return err // Closing the file is required on windows (not on linux)
	}

	fmt.Println("Data Synced!")

	// panic("Oh no what will happen now?")

	if err = os.Rename(tmp, path); err != nil {// replace target
		return err
	} 
	fmt.Println("File Renamed!")

	dir, derr := os.Open(filepath.Dir(path))


	if derr == nil{
		_ = dir.Sync()
		_ = dir.Close()
	}

	return nil
}

func randomInt() int64 {
	return time.Now().UnixNano()
}

