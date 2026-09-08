package testdata

func HandleOrderCreated(msg Message) error {
	return process(msg)
}
