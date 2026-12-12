package bot

import (
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

var (
	BotToken string
)

func Run() {
	log.Printf("Starting bot with token %s", BotToken)

	dg, err := discordgo.New("Bot created with token")
	if err != nil {
		log.Panicf("Error creating Discord session: %v", err)
		return
	}

	err = dg.Open()
	if err != nil {
		log.Panicf("Cannot open the session: %v", err)
	}

	dg.AddHandler(messageCreate)

	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent // this will need to be changed later

	log.Println("Bot is now running.  Press CTRL-C to exit.")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop

	err = dg.Close()
	if err != nil {
		log.Panicf("Error closing discord connection: %v", err)
	}
}

func sendiM(s *discordgo.Session, m *discordgo.MessageCreate, msg string) {
	file, err := os.Open("./images/iM.png")
	if err != nil {
		log.Printf("Error open images/iM.png: %v", err)
		return
	}
	defer file.Close()

	data := &discordgo.MessageSend{
		Content: msg,
		Files: []*discordgo.File{
			{
				Name:        "iM.png",
				ContentType: "image/png",
				Reader:      file,
			},
		},
	}

	_, err = s.ChannelMessageSendComplex(m.ChannelID, data)
	if err != nil {
		log.Printf("Error sending iM: %v", err)
	}
}

func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if strings.Contains(strings.ToLower(m.Content), "im") && rand.IntN(4) >= 3 {
		sendiM(s, m, "iM mentioned.")
	} else if strings.Contains(strings.ToLower(m.Content), "anubis") && rand.IntN(4) >= 3 {
		sendiM(s, m, "they used to call it iMubis.")
	}
}
