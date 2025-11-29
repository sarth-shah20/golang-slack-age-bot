package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"github.com/shomali11/slacker"
)

func printCommandEvents(analyticsChannel <- chan *slacker.CommandEvent){
	for event := range analyticsChannel{
		fmt.Println("Command Events")
		fmt.Println(event.Timestamp)
		fmt.Println(event.Command)
		fmt.Println(event.Parameters)
		fmt.Println(event.Event)
		fmt.Println()
	}
}

func main(){
	os.Setenv("SLACK_BOT_TOKEN","xoxb-9866084324499-9870482691670-BSIjXG7bwMS3Ul0WHokc42GP")
	os.Setenv("SLACK_APP_TOKEN","xapp-1-A09RNEHPHC2-9885398084273-aac6a5c6188eb6ace57fd0246362d1a270abad7f1dc6ccf4496b217a84b66ab2")

	bot := slacker.NewClient(os.Getenv("SLACK_BOT_TOKEN"), os.Getenv("SLACK_APP_TOKEN"))

	go printCommandEvents(bot.CommandEvents())

	bot.Command("My year of birth is <year>", &slacker.CommandDefinition{
		Description: "yob-calculator",
		Handler: func(botCtx slacker.BotContext, request slacker.Request, response slacker.ResponseWriter){
			year := request.Param("year")
			yob, err := strconv.Atoi(year) 
			if err != nil{
				log.Fatal(err)
			}
			age := 2025-yob 
			r := fmt.Sprintf("age is %d", age)
			response.Reply(r)
		},
	})

	ctx, cancel := context.WithCancel(context.Background()) 
	defer cancel()

	err := bot.Listen(ctx)
	if err!=nil {
		log.Fatal(err)
	}
}
