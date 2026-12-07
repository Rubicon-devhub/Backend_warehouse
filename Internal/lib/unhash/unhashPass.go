package unhash

import "golang.org/x/crypto/bcrypt"


func Unhash(hash string,passwd string)bool{
	Bhash:= []byte(hash)
	Bpasswd:= []byte(passwd)

	err:= bcrypt.CompareHashAndPassword(Bhash,Bpasswd)
	if err !=nil{
		return false
	}
	return true
}