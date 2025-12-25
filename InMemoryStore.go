package main 
import (
	"strings"
)
var _ shortner = (*InMemoryShortCodeStore)(nil)

type InMemoryShortCodeStore struct {
	store map[string]string
}

func (s *InMemoryShortCodeStore) GenerateAndStoreShortCode(url string) string {
	
	existingShortCode := s.FetchShortCode(url)
	if existingShortCode != ""{
		return existingShortCode
	}

	newShortCode := GenerateShortCode()
	s.storeShortCode(url, newShortCode)

	return newShortCode
}

func (s *InMemoryShortCodeStore) storeShortCode(url, shortCode string) error {
	lowerCaseURL := strings.ToLower(url)

	s.store[lowerCaseURL] = shortCode
	return nil

}

func (s *InMemoryShortCodeStore) FetchShortCode(url string) (shortCode string) {
	shortCode = s.store[strings.ToLower(url)]
	return
}

func (s *InMemoryShortCodeStore)FetchUrl(url string) (URL string) {
	for k,v := range s.store{
		if v == url {
			return k
		}
	}
	return ""
}