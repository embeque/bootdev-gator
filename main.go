package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/embeque/bootdev-gator/internal/config"
	"github.com/embeque/bootdev-gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

func getCommand(cliargs []string) command {
	cmd_list := cliargs[1:]
	var cmd_args []string = nil
	if len(cmd_list) > 1 {
		cmd_args = cmd_list[1:]
	}
	cmd_name := cmd_list[0]

	cmd := command{
		name:      cmd_name,
		arguments: cmd_args,
	}
	return cmd
}

func main() {
	// fmt.Printf("Hello world")
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("ConfigError:%v\n", err)
		os.Exit(1)
	}

	// database connection
	dbURL := cfg.DB_URL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("DatabaseConnectionError: cannot open connection: %v\n", err)
		os.Exit(1)
	}

	s := state{
		config: &cfg,
	}
	s.db = database.New(db)

	cmds := commands{
		registry: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)

	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)

	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	args := os.Args
	if len(args) < 2 {
		fmt.Printf("ArgumentError: Less than 2 args\n")
		os.Exit(1)
	}

	cmd := getCommand(args)

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Printf("RuningError: cannot run command dur to: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)

	// // manual update of config file
	// // cfg.SetUser("embeque")
	// recfg, err := config.Read()
	// if err != nil {
	// 	fmt.Printf("ConfigError:%v", err)
	// 	os.Exit(1)
	// }
	// fmt.Println(string(recfg.DB_URL))
	// fmt.Println(string(recfg.CurrentUserName))
}
