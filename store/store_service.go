package store

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"time"
)


//Storage service structı tanımlıyoruz
//redis istemcisini sarmala
type StorageService struct{
	redisClient *redis.Client
}

var (
	storeService = &StorageService{}
	ctx = context.Background() //
)

const CacheDuration = 6 * time.Hour


//Initializing the store service and return a store pointer
//istemciyi oluşturduk
func InitializeStore() *StorageService{
	redisClient := redis.NewClient(&redis.Options{
		Addr:		"localhost:6379",
		Password: 	"",
		DB:			0,
	})

	//redise ping atarak, ayakta mı olduğunu kontrol ediyoruz
	pong,err := redisClient.Ping(ctx).Result()
	if err !=nil {
		panic(fmt.Sprintf("Error init Redis: %v",err))
	}


	//sorun yoksa bu istemciyi depoya atarız ve geri döner
	fmt.Printf("\nRedis started succesfully: pong message = {%s}",pong)
	storeService.redisClient = redisClient
	return storeService
}

//URL Map ini storeservice e yazıyoruz 
//üretilen kısa kod ile orijinal uzun adres
//arasındaki eşleşmeyi buraya yazıyoruz
func SaveUrlMapping(shortUrl string, originalUrl string, userId string) {
	err := storeService.redisClient.Set(ctx, shortUrl,originalUrl, CacheDuration).Err()
	if err != nil {
		panic(fmt.Sprintf("Failed saving key url | Error: %v - shortUrl: %s - originalUrl: %s\n", err, shortUrl, originalUrl))
	}

}

// kısa olan url den uzun olanı döndüren
// kullanıcı kısa url e tıkladığında buraya uğraaycak ilk olarak
// sonrasında uzun url döncek buradan
func RetrieveInitialUrl(shortUrl string) string {
	result, err := storeService.redisClient.Get(ctx, shortUrl).Result()
	if err != nil {
		panic(fmt.Sprintf("Failed RetrieveInitialUrl url | Error: %v - shortUrl: %s\n", err, shortUrl))
	}
	return result
}
