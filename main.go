package main

func main() {
	cfg := &serverConfig{
		appCommands: getCommands(),
	}
	startRepl(cfg)
}