package hashpass

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)



func HashPass(pass string)(string,error){
	
	hash,err:= bcrypt.GenerateFromPassword([]byte(pass),bcrypt.DefaultCost)
	if err !=nil{
		return "",fmt.Errorf("Error hashing %s",err)
	}
	hashString := string(hash)
	return  hashString,nil
}