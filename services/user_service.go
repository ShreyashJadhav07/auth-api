package services

import (
	"log"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type UserStore struct {
	mu sync.RWMutex
	users map[string]string
}

var Store= &UserStore{
	users: make(map[string]string),
}

func (s *UserStore) CheckIfUserExists(email string) bool{
	s.mu.RLock()
	defer s.mu.RUnlock()

	_,exists:=s.users[email]
	return exists
}


func (s*UserStore) CreateUser(email string,hashedPassword string){
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[email]=hashedPassword
}

func GetHashedPassword(email string) (string,bool){

	Store.mu.RLock()
	defer Store.mu.RUnlock()
	hashedPassword,exists:=Store.users[email]
	return hashedPassword,exists

}


func HashPassword(password string) (string,error){
	hashedBytes,err:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)

	if err!=nil{
		log.Printf("Error hashing password: %v",err)
		return "",err
	}
	return string(hashedBytes),nil

}


func CheckPasswordHash(password,hash string) bool{
	err:= bcrypt.CompareHashAndPassword([]byte(hash),[]byte(password))
	return err == nil
}




