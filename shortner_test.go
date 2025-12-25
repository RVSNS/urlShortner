package main

import (
	"testing"
)

func Test_shortner(t *testing.T){
	s := InMemoryShortCodeStore{
		store: map[string]string{},
	}
	t.Run("new url addition",func(t *testing.T) {
		err := s.StoreShortCode("google.com", "ABCDEF")

		if err!= nil{
			t.Errorf("Failed to add")
		}
	})

	t.Run("Check existing code", func(t *testing.T) {
		code := s.FetchShortCode("google.com")
		
		if code == ""{
			t.Errorf("Failed to fetch short code")
		} else if code != "ABCDEF"{
			t.Errorf("Wrong ShortCode")

		}

	})

	t.Run("all caps url", func(t *testing.T) {
		err := s.StoreShortCode("GOOGLE.com", "ALPHAG")

		if err==nil{
			t.Errorf("Supposed to recive an error")
		}
	})
}