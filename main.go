package main


import (
	"fmt"
	"github.com/gin-gonic/gin" //web framework

)


func main(){
	//Gin router ı oluşturduk, logger ve recovery hazır geliyor.
	// eğer sadece router isteseydik gin.New()
	r := gin.Default()


	r.GET("/",func(c *gin.Context) {//Yaşam döngüsü boyunca taşınan bağlan
		c.JSON(200,gin.H{
			"message":"Hey Go fffUrl Shortener !",
		})						//gelen isteği okur,paylaşır kod takip eder ve yanıt yazmayı sağlar bunları tek bir arayüzde yapar
	})

	err := r.Run(":9808")//local de çalıştır


	if err != nil{
		panic(fmt.Sprintf("Failed to start the web server - error %v",err))
	}
}


















