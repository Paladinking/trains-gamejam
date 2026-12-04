package utils

import (
	"fmt"
	"math/rand"
)

var adjectiveList = []string{
	"fretful",
	"tranquil",
	"mundane",
	"toothsome",
	"lackadaisical",
	"cloistered",
	"outgoing",
	"mushy",
	"expensive",
	"selective",
	"emotional",
	"lame",
	"nebulous",
	"helpful",
	"ugly",
	"dazzling",
}

var nounList = []string{
	"equipment",
	"election",
	"climate",
	"virus",
	"song",
	"leader",
	"promotion",
	"entertainment",
	"complaint",
	"assistant",
	"committee",
	"throat",
	"year",
	"appointment",
	"apartment",
	"quantity",
}

func GenerateName() string {
	return fmt.Sprintf("%s_%s", adjectiveList[rand.Intn(len(adjectiveList))], nounList[rand.Intn(len(nounList))])
}
