package main

import (
	"fmt"
	"os"

	"github.com/embeque/gator/internal/config"
)

type state struct {
	config *config.Config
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
		fmt.Printf("ConfigError:%v", err)
		os.Exit(1)
	}
	s := state{
		config: &cfg,
	}
	cmds := commands{
		registry: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	args := os.Args
	if len(args) < 2 {
		fmt.Printf("ArgumentError: Less than 2 args")
		os.Exit(1)
	}

	cmd := getCommand(args)

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Printf("RuningError: cannot run command dur to: %v", err)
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
