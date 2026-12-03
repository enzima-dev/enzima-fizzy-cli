package commands

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/basecamp/fizzy-cli/internal/errors"
	"github.com/spf13/cobra"
)

// Epics and waves are Enzima-fork resources; the SDK has no generated
// services for them, so these commands use the account client's raw verbs.

var epicCmd = &cobra.Command{
	Use:   "epic",
	Short: "Manage epics",
	Long:  "Commands for managing board epics (groups of cards toward a bigger outcome).",
}

var epicStatuses = []string{"not_started", "in_progress", "completed"}

func epicsPath(boardID string) string {
	return fmt.Sprintf("/boards/%s/epics", boardID)
}

func epicPath(boardID, epicID string) string {
	return fmt.Sprintf("/boards/%s/epics/%s", boardID, epicID)
}

// Epic list flags
var epicListBoard string

var epicListCmd = &cobra.Command{
	Use:   "list",
	Short: "List epics for a board",
	Long:  "Lists all epics of a board, in board order.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicListBoard)
		if err != nil {
			return err
		}

		resp, err := getSDK().Get(cmd.Context(), epicsPath(boardID)+".json")
		if err != nil {
			return convertSDKError(err)
		}

		items := normalizeAny(resp.Data)
		if err := ensureItemsOnBoard(items, boardID); err != nil {
			return err
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", fmt.Sprintf("fizzy epic show <id> --board %s", boardID), "View epic"),
			breadcrumb("create", fmt.Sprintf("fizzy epic create --board %s --name \"name\"", boardID), "Create epic"),
			breadcrumb("waves", fmt.Sprintf("fizzy wave list --board %s", boardID), "List waves"),
		}

		printList(items, epicColumns, fmt.Sprintf("%d epics", dataCount(items)), breadcrumbs)
		return nil
	},
}

// Epic show flags
var epicShowBoard string

var epicShowCmd = &cobra.Command{
	Use:   "show EPIC_ID",
	Short: "Show an epic",
	Long:  "Shows an epic with its progress, dates, owner and wave.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicShowBoard)
		if err != nil {
			return err
		}

		epicID := args[0]
		resp, err := getSDK().Get(cmd.Context(), epicPath(boardID, epicID)+".json")
		if err != nil {
			return convertSDKError(err)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("cards", fmt.Sprintf("fizzy epic cards %s --board %s", epicID, boardID), "List epic cards"),
			breadcrumb("update", fmt.Sprintf("fizzy epic update %s --board %s", epicID, boardID), "Update epic"),
			breadcrumb("epics", fmt.Sprintf("fizzy epic list --board %s", boardID), "List epics"),
		}

		printDetail(normalizeAny(resp.Data), "", breadcrumbs)
		return nil
	},
}

// Shared epic create/update attribute flags
type epicAttrs struct {
	name, description, color, owner, status, wave string
	start, target                                 dateAttr
	noWave                                        bool
}

func (a epicAttrs) body() (map[string]any, error) {
	body := map[string]any{}

	if a.name != "" {
		body["name"] = a.name
	}
	if a.description != "" {
		body["description"] = a.description
	}
	if a.owner != "" {
		body["owner_id"] = a.owner
	}
	if err := a.start.apply(body, "start_date", "start"); err != nil {
		return nil, err
	}
	if err := a.target.apply(body, "target_date", "target"); err != nil {
		return nil, err
	}

	color, err := normalizeColumnColor(a.color)
	if err != nil {
		return nil, err
	}
	if color != "" {
		body["color"] = color
	}

	if a.status != "" {
		if !slices.Contains(epicStatuses, a.status) {
			return nil, errors.NewInvalidArgsError(fmt.Sprintf("--status must be one of: %v (got %q)", epicStatuses, a.status))
		}
		body["status"] = a.status
	}

	if a.wave != "" && a.noWave {
		return nil, errors.NewInvalidArgsError("--wave and --no-wave are mutually exclusive")
	}
	if a.wave != "" {
		body["wave_id"] = a.wave
	} else if a.noWave {
		body["wave_id"] = nil
	}

	return body, nil
}

func idFrom(item any) string {
	if m, ok := item.(map[string]any); ok {
		if id, ok := m["id"]; ok && id != nil {
			return fmt.Sprintf("%v", id)
		}
	}
	return ""
}

// Epic create flags
var epicCreateBoard string
var epicCreateAttrs epicAttrs

var epicCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an epic",
	Long:  "Creates a new epic on a board, optionally inside a wave.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicCreateBoard)
		if err != nil {
			return err
		}
		if epicCreateAttrs.name == "" {
			return newRequiredFlagError("name")
		}

		body, err := epicCreateAttrs.body()
		if err != nil {
			return err
		}

		resp, err := getSDK().Post(cmd.Context(), epicsPath(boardID)+".json", map[string]any{"epic": body})
		if err != nil {
			return convertSDKError(err)
		}

		items := normalizeAny(resp.Data)
		var breadcrumbs []Breadcrumb
		if epicID := idFrom(items); epicID != "" {
			breadcrumbs = []Breadcrumb{
				breadcrumb("show", fmt.Sprintf("fizzy epic show %s --board %s", epicID, boardID), "View epic"),
				breadcrumb("add-card", fmt.Sprintf("fizzy epic add-card %s --board %s --card <number>", epicID, boardID), "Add a card to the epic"),
			}
		}

		if location := resp.Headers.Get("Location"); location != "" {
			printMutationWithLocation(items, location, breadcrumbs)
		} else {
			printMutation(items, "", breadcrumbs)
		}
		return nil
	},
}

// Epic update flags
var epicUpdateBoard string
var epicUpdateAttrs epicAttrs

var epicUpdateCmd = &cobra.Command{
	Use:   "update EPIC_ID...",
	Short: "Update one or more epics",
	Long:  "Updates epics with the same attributes. Use --wave to move them into a wave or --no-wave to take them out, --no-target to leave them without a deadline.",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicUpdateBoard)
		if err != nil {
			return err
		}

		body, err := epicUpdateAttrs.body()
		if err != nil {
			return err
		}
		if len(body) == 0 {
			return errors.NewInvalidArgsError("nothing to update: pass at least one attribute flag")
		}

		epicIDs, err := splitIDs(args)
		if err != nil {
			return err
		}

		var single any = map[string]any{}
		results, batchErr := runBatch(epicIDs, func(epicID string) error {
			resp, err := getSDK().Patch(cmd.Context(), epicPath(boardID, epicID)+".json", map[string]any{"epic": body})
			if err != nil {
				return convertSDKError(err)
			}
			if result := normalizeAny(resp.Data); result != nil {
				single = result
			}
			return nil
		})
		if len(epicIDs) == 1 && batchErr != nil {
			return batchSingleError(results)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", fmt.Sprintf("fizzy epic show %s --board %s", epicIDs[0], boardID), "View epic"),
			breadcrumb("epics", fmt.Sprintf("fizzy epic list --board %s", boardID), "List epics"),
		}
		printBatch(results, single, breadcrumbs)
		return batchErr
	},
}

// Epic delete flags
var epicDeleteBoard string

var epicDeleteCmd = &cobra.Command{
	Use:   "delete EPIC_ID",
	Short: "Delete an epic",
	Long:  "Deletes an epic. Its cards stay on the board, just unlinked.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicDeleteBoard)
		if err != nil {
			return err
		}

		if _, err := getSDK().Delete(cmd.Context(), epicPath(boardID, args[0])+".json"); err != nil {
			return convertSDKError(err)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("epics", fmt.Sprintf("fizzy epic list --board %s", boardID), "List epics"),
		}
		printMutation(map[string]any{"deleted": true}, "", breadcrumbs)
		return nil
	},
}

// Epic cards flags
var epicCardsBoard string
var epicCardsPage int
var epicCardsAll bool

var epicCardsCmd = &cobra.Command{
	Use:   "cards EPIC_ID",
	Short: "List the cards of an epic",
	Long:  "Lists the cards linked to an epic.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}
		if err := checkLimitAll(epicCardsAll); err != nil {
			return err
		}

		boardID, err := requireBoard(epicCardsBoard)
		if err != nil {
			return err
		}

		epicID := args[0]
		path := epicPath(boardID, epicID) + "/cards.json"
		if epicCardsPage > 0 {
			path += "?page=" + strconv.Itoa(epicCardsPage)
		}

		ac := getSDK()
		var items any
		var linkNext string

		if epicCardsAll {
			pages, err := ac.GetAll(cmd.Context(), path)
			if err != nil {
				return convertSDKError(err)
			}
			items = jsonAnySlice(pages)
		} else {
			resp, err := ac.Get(cmd.Context(), path)
			if err != nil {
				return convertSDKError(err)
			}
			items = normalizeAny(resp.Data)
			linkNext = parseSDKLinkNext(resp)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", "fizzy card show <number>", "View card"),
			breadcrumb("add-card", fmt.Sprintf("fizzy epic add-card %s --board %s --card <number>", epicID, boardID), "Add a card"),
		}

		summary := fmt.Sprintf("%d cards", dataCount(items))
		printListPaginated(items, cardColumns, linkNext != "", linkNext, epicCardsAll, summary, breadcrumbs)
		return nil
	},
}

// Epic add-card / remove-card flags
var epicAddCardBoard string
var epicAddCardNumbers []string
var epicRemoveCardNumbers []string

var epicAddCardCmd = &cobra.Command{
	Use:   "add-card EPIC_ID",
	Short: "Add cards to an epic",
	Long:  "Links cards (by number) to an epic, replacing any epic they had. Pass --card repeatedly or comma-separated.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}
		if len(epicAddCardNumbers) == 0 {
			return newRequiredFlagError("card")
		}

		boardID, err := requireBoard(epicAddCardBoard)
		if err != nil {
			return err
		}

		epicID := args[0]
		numbers, err := splitIDs(epicAddCardNumbers)
		if err != nil {
			return err
		}

		results, batchErr := runBatch(numbers, func(number string) error {
			return setCardEpic(cmd, number, epicID)
		})
		if len(numbers) == 1 && batchErr != nil {
			return batchSingleError(results)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("cards", fmt.Sprintf("fizzy epic cards %s --board %s", epicID, boardID), "List epic cards"),
			breadcrumb("card", fmt.Sprintf("fizzy card show %s", numbers[0]), "View card"),
		}
		printBatch(results, map[string]any{"card": numbers[0], "epic_id": epicID}, breadcrumbs)
		return batchErr
	},
}

var epicRemoveCardCmd = &cobra.Command{
	Use:   "remove-card",
	Short: "Remove cards from their epic",
	Long:  "Unlinks cards (by number) from whatever epic they belong to. Pass --card repeatedly or comma-separated.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}
		if len(epicRemoveCardNumbers) == 0 {
			return newRequiredFlagError("card")
		}

		numbers, err := splitIDs(epicRemoveCardNumbers)
		if err != nil {
			return err
		}

		results, batchErr := runBatch(numbers, func(number string) error {
			return setCardEpic(cmd, number, "")
		})
		if len(numbers) == 1 && batchErr != nil {
			return batchSingleError(results)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("card", fmt.Sprintf("fizzy card show %s", numbers[0]), "View card"),
		}
		printBatch(results, map[string]any{"card": numbers[0], "epic_id": nil}, breadcrumbs)
		return batchErr
	},
}

// Epic block / unblock flags
var epicBlockBoard string
var epicBlockReason string
var epicUnblockBoard string

var epicBlockCmd = &cobra.Command{
	Use:   "block EPIC_ID",
	Short: "Flag an epic as waiting on the client",
	Long:  "Marks an epic as blocked by an external dependency, which takes it out of the overdue count. Blocking again updates the reason.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicBlockBoard)
		if err != nil {
			return err
		}

		epicID := args[0]
		resp, err := getSDK().Post(cmd.Context(), epicPath(boardID, epicID)+"/blockage.json", blockageBody(epicBlockReason))
		if err != nil {
			return convertSDKError(err)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", fmt.Sprintf("fizzy epic show %s --board %s", epicID, boardID), "View epic"),
			breadcrumb("unblock", fmt.Sprintf("fizzy epic unblock %s --board %s", epicID, boardID), "Unblock epic"),
		}
		printMutation(normalizeAny(resp.Data), "", breadcrumbs)
		return nil
	},
}

var epicUnblockCmd = &cobra.Command{
	Use:   "unblock EPIC_ID",
	Short: "Clear an epic's waiting-on-client flag",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireAuthAndAccount(); err != nil {
			return err
		}

		boardID, err := requireBoard(epicUnblockBoard)
		if err != nil {
			return err
		}

		epicID := args[0]
		if _, err := getSDK().Delete(cmd.Context(), epicPath(boardID, epicID)+"/blockage.json"); err != nil {
			return convertSDKError(err)
		}

		breadcrumbs := []Breadcrumb{
			breadcrumb("show", fmt.Sprintf("fizzy epic show %s --board %s", epicID, boardID), "View epic"),
		}
		printMutation(map[string]any{"blocked": false}, "", breadcrumbs)
		return nil
	},
}

// The card update endpoint only reads epic_id from the nested "card" key,
// and an empty string clears it.
func setCardEpic(cmd *cobra.Command, cardNumber, epicID string) error {
	body := map[string]any{"card": map[string]any{"epic_id": epicID}}
	if _, err := getSDK().Patch(cmd.Context(), "/cards/"+cardNumber+".json", body); err != nil {
		return convertSDKError(err)
	}
	return nil
}

func addEpicAttrFlags(cmd *cobra.Command, attrs *epicAttrs, nameUsage string) {
	cmd.Flags().StringVar(&attrs.name, "name", "", nameUsage)
	cmd.Flags().StringVar(&attrs.description, "description", "", "Epic description")
	cmd.Flags().StringVar(&attrs.color, "color", "", "Epic color ("+columnColorNamesHelp+")")
	cmd.Flags().StringVar(&attrs.owner, "owner", "", "Owner user ID")
	addDateFlags(cmd, &attrs.start, "start", "Start date (YYYY-MM-DD)")
	addDateFlags(cmd, &attrs.target, "target", "Target date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&attrs.status, "status", "", "Status (not_started, in_progress, completed)")
	cmd.Flags().StringVar(&attrs.wave, "wave", "", "Wave ID to put the epic in")
	cmd.Flags().BoolVar(&attrs.noWave, "no-wave", false, "Take the epic out of its wave")
}

func init() {
	rootCmd.AddCommand(epicCmd)

	epicListCmd.Flags().StringVar(&epicListBoard, "board", "", "Board ID (required)")
	epicCmd.AddCommand(epicListCmd)

	epicShowCmd.Flags().StringVar(&epicShowBoard, "board", "", "Board ID (required)")
	epicCmd.AddCommand(epicShowCmd)

	epicCreateCmd.Flags().StringVar(&epicCreateBoard, "board", "", "Board ID (required)")
	addEpicAttrFlags(epicCreateCmd, &epicCreateAttrs, "Epic name (required)")
	epicCmd.AddCommand(epicCreateCmd)

	epicUpdateCmd.Flags().StringVar(&epicUpdateBoard, "board", "", "Board ID (required)")
	addEpicAttrFlags(epicUpdateCmd, &epicUpdateAttrs, "Epic name")
	epicCmd.AddCommand(epicUpdateCmd)

	epicDeleteCmd.Flags().StringVar(&epicDeleteBoard, "board", "", "Board ID (required)")
	epicCmd.AddCommand(epicDeleteCmd)

	epicCardsCmd.Flags().StringVar(&epicCardsBoard, "board", "", "Board ID (required)")
	epicCardsCmd.Flags().IntVar(&epicCardsPage, "page", 0, "Page number")
	epicCardsCmd.Flags().BoolVar(&epicCardsAll, "all", false, "Fetch all pages")
	epicCmd.AddCommand(epicCardsCmd)

	epicAddCardCmd.Flags().StringVar(&epicAddCardBoard, "board", "", "Board ID (required)")
	epicAddCardCmd.Flags().StringSliceVar(&epicAddCardNumbers, "card", nil, "Card number (required; repeatable or comma-separated)")
	epicCmd.AddCommand(epicAddCardCmd)

	epicRemoveCardCmd.Flags().StringSliceVar(&epicRemoveCardNumbers, "card", nil, "Card number (required; repeatable or comma-separated)")
	epicCmd.AddCommand(epicRemoveCardCmd)

	epicBlockCmd.Flags().StringVar(&epicBlockBoard, "board", "", "Board ID (required)")
	epicBlockCmd.Flags().StringVar(&epicBlockReason, "reason", "", "What the epic is waiting on")
	epicCmd.AddCommand(epicBlockCmd)

	epicUnblockCmd.Flags().StringVar(&epicUnblockBoard, "board", "", "Board ID (required)")
	epicCmd.AddCommand(epicUnblockCmd)
}
