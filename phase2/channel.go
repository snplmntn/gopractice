package phase2

import (
	"fmt"
	"math/rand"
	"time"
)

func CheckChickenPrice(website *string, c *chan string, MAX_PRICE *float32) {
	for {
		time.Sleep(time.Second*1)
		var chicken_price = rand.Float32()*280
		if chicken_price<*MAX_PRICE{
			fmt.Printf("\nChicken Price: %v", chicken_price)
			*c <- *website
			break
		}
	}
}
func CheckTofuPrice(website *string, t *chan string, MAX_PRICE *float32) {
	for {
		time.Sleep(time.Second*1)
		var tofu_price = rand.Float32()*40
		if tofu_price<*MAX_PRICE{
			fmt.Printf("\nTofu Price: %v", tofu_price)
			*t <- *website
			break
		}
	}
}


func SendMessage(chickenChannel *chan string, tofuChannel *chan string) {
	select {
		case website := <-*chickenChannel:
			fmt.Printf("\nText Sent: Found a deal on chicken at %v.", website)
		case website := <-*tofuChannel:
			fmt.Printf("\nEmail Sent: Found a deal on tofu at %v.", website)
	} 
}