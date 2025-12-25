package main

import (
	"log"
	"os"
	"strings"
	"sync"
)

var _ shortner = (*FileURLStore)(nil)

type FileURLStore struct {
	InMemory map[string]string
	filePath string
	rWLock sync.RWMutex
}

func NewFileURLStore(filePath string) *FileURLStore{
	store :=  &FileURLStore{
		map[string]string{},
		filePath,
		sync.RWMutex{},
	}

	store.readFileIntoMap()

}

func (f *FileURLStore) readFileIntoMap(){
	f.rWLock.Lock()
	defer f.rWLock.Unlock()

	// Assign empty map if file is empty 
	file, err := os.Stat(f.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			_, fileCreationErr:=os.Create(f.filePath)
			if fileCreationErr != nil {
				panic("Unabble to create a file")
			}
		}
	}
}


func (f *FileURLStore) GenerateAndStoreShortCode(url string) string {

}

func (f *FileURLStore) storeShortCode(url, shortCode string) error {

}

func (f *FileURLStore) FetchShortCode(url string) string {

} 

func (f *FileURLStore) FetchUrl(shortCode string) string {

}

