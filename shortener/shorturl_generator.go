package shortener

import (
	"crypto/sha256"
	"fmt"
	"github.com/itchyny/base58-go"
	"os"
	"math/big"
)


//32 baytlık özet çıkarır
func sha2560f(input string) []byte{
	algorithm := sha256.New() //
	algorithm.Write([]byte(input))	//input u byte haline çevir ve algoritmaya ver özetlesin
	return algorithm.Sum(nil) //algoritmanın çıktısını döndür
}


//base58 kodlama 32baytlık özeti bitcoin alfabesiyle metne çevirir
func base58Encoded(bytes []byte) string{
	encoding := base58.BitcoinEncoding	//base58 bitcoin encoding yapan bir paramtere
	encoded, err := encoding.Encode(bytes)
	
	//başarılı şifreledi mi
	if err != nil{
		fmt.Println(err.Error())
		os.Exit(1)
	}

	//encoded byte tabanlı olduğundan string olması gerekmekte
	return string(encoded)	//encoded olan şeyi string olarak döndürüyoruz
}


func GenerateShortLink(initialLink string, userId string) string {
	urlHashBytes := sha2560f(initialLink + userId)
	generatedNumber := new(big.Int).SetBytes(urlHashBytes).Uint64()
	finalString := base58Encoded([]byte(fmt.Sprintf("%d", generatedNumber)))
	return finalString[:8]
}

