package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Card block / unblock flags
var cardBlockReason string

var cardBlockCmd = &cobra.Command{
	Use:   "block CARD_NUMBER",
	Short: "Flag a card as waiting on the client",
	Long:  "Marks a card as blocked by an external dependency (files, contract, CNPJ…), which keeps it out of the overdue count. Blocking again updates the reason.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		cardNumber := args[0]
		resp, err := getSDK().Post(cmd.Context(), "/cards/"+cardNumber+"/blockage.json", blockageBody(cardBlockReason))
		if err != nil {
			return convertSDKError(err)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", fmt.Sprintf("fizzy card show %s", cardNumber), "View card"),
			breadcrumb("unblock", fmt.Sprintf("fizzy card unblock %s", cardNumber), "Unblock card"),
		}
		printMutation(normalizeAny(resp.Data), "", breadcrumbs)
		return nil
	},
}

var cardUnblockCmd = &cobra.Command{
	Use:   "unblock CARD_NUMBER",
	Short: "Clear a card's waiting-on-client flag",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		cardNumber := args[0]
		if _, err := getSDK().Delete(cmd.Context(), "/cards/"+cardNumber+"/blockage.json"); err != nil {
			return convertSDKError(err)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", fmt.Sprintf("fizzy card show %s", cardNumber), "View card"),
		}
		printMutation(map[string]any{"blocked": false}, "", breadcrumbs)
		return nil
	},
}

func blockageBody(reason string) map[string]any {
	blockage := map[string]any{}
	if reason != "" {
		blockage["reason"] = reason
	}
	return map[string]any{"blockage": blockage}
}

func init() {
	cardBlockCmd.Flags().StringVar(&cardBlockReason, "reason", "", "What the card is waiting on")
	cardCmd.AddCommand(cardBlockCmd)
	cardCmd.AddCommand(cardUnblockCmd)
}
