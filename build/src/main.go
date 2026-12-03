package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/slack-io/slacker"
)

func drupalUliCmd(ctx *slacker.CommandContext) {
	request := ctx.Request()
	uri := request.Param("uri")
	namespace := request.StringParam("namespace", "prod")
	uid := request.StringParam("uid", "1")
	fmt.Printf("[drupal-uli] (%s) %s/%s\n", uid, uri, namespace)
	for _, msg := range []string{
		checkParam("uri", uri, validUri),
		checkParam("namespace", namespace, validNamespace),
		checkParam("uid", uid, validDrupalUid),
	} {
		if msg != "" {
			ctx.Response().Reply(msg)
			return
		}
	}
	drupalUli, errorMsg := executeDrupalUli(uri, namespace, uid)
	if errorMsg != "" {
		ctx.Response().Reply(errorMsg)
	} else {
		ctx.Response().Reply(formatSlackUliString(drupalUli))
	}
}

func reservesUliCmd(ctx *slacker.CommandContext) {
	request := ctx.Request()
	user := request.Param("user")
	namespace := request.StringParam("namespace", "prod")
	ref := request.StringParam("ref", "/")
	campus := request.StringParam("campus", "unb")
	fmt.Printf("[reserves-uli] (%s/%s) %s %s\n", user, campus, namespace, ref)
	// reply only to the requester: the link logs in whoever opens it first
	ephemeral := slacker.WithEphemeral()
	if _, ok := reservesSiteUrls[namespace]; !ok {
		ctx.Response().Reply("Error! namespace must be dev or prod", ephemeral)
		return
	}
	for _, msg := range []string{
		checkParam("user", user, validReservesUser),
		checkParam("ref", ref, validReservesRef),
		checkParam("campus", campus, validCampus),
	} {
		if msg != "" {
			ctx.Response().Reply(msg, ephemeral)
			return
		}
	}
	link, errorMsg := executeReservesUli(namespace, user, ref, campus)
	if errorMsg != "" {
		ctx.Response().Reply(errorMsg, ephemeral)
	} else if !strings.HasPrefix(link, "http") {
		ctx.Response().Reply("Error! Unexpected output:\n"+formatSlackCode(link), ephemeral)
	} else {
		ctx.Response().Reply(formatSlackUliString(link), ephemeral)
	}
}

func main() {
	bot := slacker.NewClient(os.Getenv("SLACK_BOT_TOKEN"), os.Getenv("SLACK_APP_TOKEN"))

	bot.AddCommand(&slacker.CommandDefinition{
		Command:     "drupal-uli {uri} {namespace} {uid}",
		Description: "Retrieves a Drupal site admin ULI link",
		Examples:    []string{"drupal-uli bnald.lib.unb.ca prod 1"},
		Handler:     drupalUliCmd,
	})

	bot.AddCommand(&slacker.CommandDefinition{
		Command:     "reserves-uli {user} {namespace} {ref} {campus}",
		Description: "Retrieves a one-time Reserves login link for a user (namespace: dev or prod, default prod)",
		Examples: []string{
			"reserves-uli jmackenz",
			"reserves-uli j7ib dev /viewAllSections",
		},
		Handler: reservesUliCmd,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := bot.Listen(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
