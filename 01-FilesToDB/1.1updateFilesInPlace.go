/*
Here the filename is the key and the file itself is the value.

O_CREATE flag creates the file that does not exist.
O_TRUNC discards the previous file data if the file already exists.

In go Sync calls fSync()


But this method will fail atomicity and durability requirements.

*/


func SaveData1(path string, data [] byte) error{
	fp, err = os.OpenFile(path, os.O_WRONLY | os.O_CREATE | os.O_TRUNC, 0664)

	if err != nil{
		return err
	}

	defer fp.Close()

	_, fp = fp.Write(data)


	if err != nil{
		return err
	}

	return fp.Sync() // fsync
}
