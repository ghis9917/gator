package main

import (
	"fmt"
	"html"

	"github.com/ghis9917/config"
	"github.com/ghis9917/database"
)

// =============Basic structs================

type State struct {
	cfg *config.Config
	db  *database.Queries
}

type Command struct {
	name string
	args []string
}

// =============Commands class================

type Commands struct {
	cmds map[string]func(*State, Command) error
}

func (cmds *Commands) run(s *State, cmd Command) error {

	if _, ok := cmds.cmds[cmd.name]; !ok {
		return fmt.Errorf("Command does not exist: %s", cmd.name)
	}

	if err := cmds.cmds[cmd.name](s, cmd); err != nil {
		return err
	}

	return nil
}

func (cmds *Commands) register(name string, f func(*State, Command) error) {

	cmds.cmds[name] = f

}

// =============RSS================
type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (f *RSSFeed) Print() {
	// fmt.Printf("Channel.Title: %s\n", html.UnescapeString(f.Channel.Title))
	// fmt.Printf("Channel.Link: %s\n", f.Channel.Link)
	// fmt.Printf("Channel.Description: %s\n", html.UnescapeString(f.Channel.Description))
	// fmt.Println("Channel.Items:")
	for idx, item := range f.Channel.Item {
		fmt.Printf("* Item N.%d: %s\n", idx, html.UnescapeString(item.Title))
		// fmt.Printf("\tItem_%d.Link: %s\n", idx, item.Link)
		// fmt.Printf("\tItem_%d.Description: %s\n", idx, html.UnescapeString(item.Description))
		// fmt.Printf("\tItem_%d.PubDate: %s\n", idx, item.Description)
	}
}
