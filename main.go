package main

func main() {
	cfg := &serverConfig{
		appCommands: getCommands(),
		next: nil,
		previous: nil,
	}
	startRepl(cfg)
}