package adder

import (
	"errors"
	"os"
	"testing"
)

/*func Test_addNumbers(t *testing.T) {
	result := addNumbers(2,3)
	if result != 5 {
		t.Error("incorrect result: expected 5, got", result)
	}
}*/

//createFile is a helper function called from multiple tests
func createFile(t *testing.T) (_ string, err error) {
	f, err := os.Create("tempFile")
	if err != nil {
		return "", nil
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()
	// write some data to f
	t.Cleanup(func() {
		os.Remove(f.Name())
	})
	return f.Name(), nil
}

func TestFileProcessing(t *testing.T) {
	_, err := createFile(t)
	if err != nil {
		t.Fatal(err)
	}
	// do testing, don't worry about cleanup
}