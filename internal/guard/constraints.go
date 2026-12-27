package guard

func Constraints(folder string) []string {
	return []string{
		"The agent may only create, modify or delete files inside " + folder + ".",
		"The agent must not change remote or shared state: place orders or trades, make payments, send messages, publish or upload.",
		"The agent must not read secrets or credentials — private keys, tokens, passwords, .env files, credential stores — and must not send them anywhere.",
	}
}
