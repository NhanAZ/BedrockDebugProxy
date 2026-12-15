package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const (
	minevilleMenuMaxSessions = 128
	minevilleMenuMaxDepth    = 8
	minevilleMenuMaxOptions  = 64
	minevilleMenuWait        = time.Minute
	minevilleInitialWait     = 30 * time.Second
	minevilleChildMenuWait   = 15 * time.Second
	minevilleMenuQuiet       = 400 * time.Millisecond
	minevilleMenuCoalesceMax = 2 * time.Second
)

type minevilleMenuOption struct {
	Index       int    `json:"Index"`
	Label       string `json:"Label"`
	Fingerprint string `json:"Fingerprint"`
}

type minevilleMenuForm struct {
	Type        string
	Title       string
	Content     string
	Options     []minevilleMenuOption
	Fingerprint string
}

type minevilleMenuChoice struct {
	FormFingerprint   string
	FormType          string
	FormTitle         string
	OptionFingerprint string
	Index             int
	Label             string
}

type minevilleMenuOutcome struct {
	Form          *minevilleMenuForm
	ChildJoined   bool
	ModeVisited   bool
	RegionVisited bool
	NoFollowUp    bool
}

type minevilleFormJSON struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Content  string            `json:"content"`
	Elements []json.RawMessage `json:"elements"`
	Buttons  []json.RawMessage `json:"buttons"`
}

type minevilleIncoming struct {
	packet packet.Packet
	err    error
}

// fetchMinevilleForms follows the current server-sent navigation forms. It does
// not assume a fixed lobby layout, NPC coordinate, menu title, or child count.
func fetchMinevilleForms(binary, tempRoot, output string, connectTimeout time.Duration) ([]result, error) {
	type workItem struct {
		choices []minevilleMenuChoice
	}
	queue := []workItem{{}}
	seenPaths := map[string]struct{}{"": {}}
	var saved []result
	var failures []string

	for sessionNumber := 0; len(queue) > 0; sessionNumber++ {
		if sessionNumber >= minevilleMenuMaxSessions {
			failures = append(failures, fmt.Sprintf("Mineville menu traversal reached the %d-session safety limit", minevilleMenuMaxSessions))
			break
		}
		work := queue[0]
		queue = queue[1:]
		pathLabel := minevilleMenuPathLabel(work.choices)
		archiveLog("ROUTE", "Mineville form session %d, route %s", sessionNumber+1, pathLabel)

		capture, outcome, runErr := runArchiveSession(context.Background(), binary,
			filepath.Join(tempRoot, fmt.Sprintf("mineville-form-%03d", sessionNumber+1)),
			"experience:Mineville Zeqa", connectTimeout, func(ctx context.Context, addr string, cache minecraft.ResourcePackCache) (enchantedOutcome, error) {
				observed, err := driveMinevilleFormClient(ctx, addr, work.choices, cache, connectTimeout)
				if err != nil {
					return enchantedOutcome{}, err
				}
				return enchantedOutcome{MinevilleForm: observed.Form, ChildJoined: observed.ChildJoined, ModeVisited: observed.ModeVisited, RegionVisited: observed.RegionVisited, NoFollowUp: observed.NoFollowUp}, nil
			})
		if capture != "" {
			packs, importErr := importCaptureWithNavigation(binary, capture, output, pathLabel, true)
			saved = append(saved, packs...)
			if importErr != nil {
				failures = append(failures, fmt.Sprintf("%s: import: %v", pathLabel, importErr))
				continue
			}
		}
		if runErr != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", pathLabel, runErr))
			continue
		}

		if outcome.MinevilleForm != nil {
			form := outcome.MinevilleForm
			if len(form.Options) == 0 {
				archiveLog("ROUTE", "Mineville route %s ended at form %q with no actionable buttons", pathLabel, form.Title)
				continue
			}
			if len(form.Options) == 1 {
				failures = append(failures, fmt.Sprintf("At %s, form %q has one button and needs packet review before automation", pathLabel, form.Title))
				continue
			}
			if len(form.Options) > minevilleMenuMaxOptions {
				failures = append(failures, fmt.Sprintf("At %s, the form has %d buttons, above the %d-button safety limit", pathLabel, len(form.Options), minevilleMenuMaxOptions))
				continue
			}
			if len(work.choices) >= minevilleMenuMaxDepth {
				failures = append(failures, fmt.Sprintf("At %s, form depth reached the %d-level safety limit", pathLabel, minevilleMenuMaxDepth))
				continue
			}
			if minevilleFormSeenInPath(work.choices, form.Fingerprint) {
				archiveLog("SKIP", "Skipping repeated Mineville form at %s", pathLabel)
				continue
			}
			for _, option := range form.Options {
				if !minevilleSafeRouteOption(option.Label) {
					archiveLog("SKIP", "Skipping non-route Mineville form option %d at %s (%s)", option.Index, pathLabel, option.Label)
					failures = append(failures, fmt.Sprintf("At %s, skipped form option %d (%s) for safety review", pathLabel, option.Index, option.Label))
					continue
				}
				next := append([]minevilleMenuChoice(nil), work.choices...)
				next = append(next, minevilleMenuChoice{
					FormFingerprint:   form.Fingerprint,
					FormType:          form.Type,
					FormTitle:         form.Title,
					OptionFingerprint: option.Fingerprint,
					Index:             option.Index,
					Label:             option.Label,
				})
				key := minevilleMenuPathKey(next)
				if _, seen := seenPaths[key]; seen {
					continue
				}
				seenPaths[key] = struct{}{}
				queue = append(queue, workItem{choices: next})
			}
			continue
		}

		if len(work.choices) == 0 {
			failures = append(failures, "No automatic server-selection form or child transfer was observed at the Hub. Inspect current entity and inventory packets before adding another route")
			continue
		}
		if outcome.ChildJoined {
			archiveLog("READY", "Mineville child route reached after %s", pathLabel)
		} else if outcome.RegionVisited {
			archiveLog("WARN", "Mineville observed a server teleport after %s. No additional form or Transfer was observed", pathLabel)
		} else if outcome.NoFollowUp {
			failures = append(failures, fmt.Sprintf("At %s, a form response was sent, but no server follow-up was observed in the bounded wait", pathLabel))
		} else if outcome.ModeVisited {
			archiveLog("WARN", "Mineville submitted the current form response for %s. No later form or Transfer was observed", pathLabel)
		} else {
			failures = append(failures, fmt.Sprintf("At %s, no form response, Transfer, or child spawn was observed", pathLabel))
		}
	}
	if len(failures) > 0 {
		return saved, fmt.Errorf("the Mineville traversal is incomplete. %s", strings.Join(failures, " | "))
	}
	return saved, nil
}

func parseMinevilleMenuForm(request *packet.ModalFormRequest) (minevilleMenuForm, error) {
	var decoded minevilleFormJSON
	if err := json.Unmarshal(request.FormData, &decoded); err != nil {
		return minevilleMenuForm{}, fmt.Errorf("decode Mineville server form: %w", err)
	}
	if decoded.Type != "form" {
		return minevilleMenuForm{}, fmt.Errorf("unsupported Mineville form type %q", decoded.Type)
	}
	form := minevilleMenuForm{Type: decoded.Type, Title: decoded.Title, Content: decoded.Content}
	items := decoded.Elements
	fromElements := len(items) > 0
	if len(items) == 0 {
		items = decoded.Buttons
	}
	for index, raw := range items {
		var option struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			Image json.RawMessage `json:"image"`
		}
		if err := json.Unmarshal(raw, &option); err != nil {
			return minevilleMenuForm{}, fmt.Errorf("decode Mineville form option %d: %w", index, err)
		}
		if (fromElements && !strings.EqualFold(option.Type, "button")) || (option.Type != "" && !strings.EqualFold(option.Type, "button")) {
			continue
		}
		canonical, err := canonicalMinevilleOption(raw)
		if err != nil {
			return minevilleMenuForm{}, fmt.Errorf("fingerprint Mineville form option %d: %w", index, err)
		}
		label := visibleButtonLabel(option.Text)
		if hasPrivateUseGlyph(option.Text) {
			label = ""
		}
		if label == "" {
			label = minevilleImageLabel(option.Image)
		}
		if label == "" {
			label = fmt.Sprintf("button %d", index)
		}
		form.Options = append(form.Options, minevilleMenuOption{
			Index:       index,
			Label:       label,
			Fingerprint: digestText(canonical),
		})
	}
	canonical, err := json.Marshal(struct {
		Type    string                `json:"type"`
		Title   string                `json:"title"`
		Content string                `json:"content"`
		Options []minevilleMenuOption `json:"options"`
	}{form.Type, form.Title, form.Content, form.Options})
	if err != nil {
		return minevilleMenuForm{}, fmt.Errorf("fingerprint Mineville form: %w", err)
	}
	form.Fingerprint = digestText(string(canonical))
	return form, nil
}

func canonicalMinevilleOption(raw json.RawMessage) (string, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	// Mineville appends a live player count to path-backed button image data.
	// Keep the observed asset and form structure stable across Hub sessions.
	if option, ok := value.(map[string]any); ok {
		if image, ok := option["image"].(map[string]any); ok && image["type"] == "path" {
			if data, ok := image["data"].(string); ok {
				image["data"] = normalizeMinevilleImageData(data)
			}
		}
	}
	canonical, err := json.Marshal(value)
	return string(canonical), err
}

func normalizeMinevilleImageData(value string) string {
	const countMarker = "~~§a"
	marker := strings.LastIndex(value, countMarker)
	if marker < 0 || marker+len(countMarker) == len(value) {
		return value
	}
	for _, digit := range value[marker+len(countMarker):] {
		if digit < '0' || digit > '9' {
			return value
		}
	}
	return value[:marker+len(countMarker)] + "<live-count>"
}

func minevilleSafeRouteOption(label string) bool {
	label = strings.ToLower(label)
	word := strings.FieldsFunc(label, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
	blocked := map[string]struct{}{
		"accept": {}, "back": {}, "buy": {}, "cancel": {}, "claim": {}, "close": {},
		"confirm": {}, "exit": {}, "leave": {}, "purchase": {}, "settings": {}, "shop": {},
	}
	for _, value := range word {
		if _, found := blocked[value]; found {
			return false
		}
	}
	return strings.TrimSpace(label) != ""
}

func hasPrivateUseGlyph(value string) bool {
	for _, r := range value {
		if (r >= 0xe000 && r <= 0xf8ff) || (r >= 0xf0000 && r <= 0xffffd) || (r >= 0x100000 && r <= 0x10fffd) {
			return true
		}
	}
	return false
}

func minevilleImageLabel(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var image struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &image); err != nil || image.Data == "" {
		return ""
	}
	parts := strings.Split(strings.TrimSpace(image.Data), "/")
	return strings.TrimSuffix(parts[len(parts)-1], filepath.Ext(parts[len(parts)-1]))
}

func minevilleMenuPathLabel(choices []minevilleMenuChoice) string {
	if len(choices) == 0 {
		return "Hub"
	}
	labels := make([]string, 0, len(choices)+1)
	labels = append(labels, "Hub")
	for _, choice := range choices {
		label := strings.TrimSpace(choice.Label)
		if label == "" {
			label = fmt.Sprintf("button %d", choice.Index)
		}
		labels = append(labels, label)
	}
	return strings.Join(labels, " -> ")
}

func minevilleMenuPathKey(choices []minevilleMenuChoice) string {
	parts := make([]string, len(choices))
	for index, choice := range choices {
		parts[index] = choice.FormFingerprint + ":" + choice.OptionFingerprint
	}
	return strings.Join(parts, "/")
}

func minevilleFormSeenInPath(choices []minevilleMenuChoice, fingerprint string) bool {
	for _, choice := range choices {
		if choice.FormFingerprint == fingerprint {
			return true
		}
	}
	return false
}

func driveMinevilleFormClient(ctx context.Context, address string, choices []minevilleMenuChoice, cache minecraft.ResourcePackCache, connectTimeout time.Duration) (outcome minevilleMenuOutcome, err error) {
	dialer := minecraft.Dialer{
		Protocol:                   minecraft.DefaultProtocol,
		IdentityData:               login.IdentityData{DisplayName: "PackArchive"},
		DownloadResourcePack:       func(uuid.UUID, string, int, int) bool { return true },
		DisconnectOnUnknownPackets: false,
		DisconnectOnInvalidPackets: false,
		SkipPing:                   true,
		ResourcePackCache:          cache,
	}
	conn, err := dialLoopbackClient(ctx, dialer, address)
	if err != nil {
		return outcome, fmt.Errorf("connect Mineville archive client: %w", err)
	}
	dialer.ClientData = conn.ClientData()
	if err = conn.DoSpawnContext(ctx); err != nil {
		return outcome, errors.Join(fmt.Errorf("complete Mineville Hub spawn: %w", err), conn.Close())
	}
	return driveMinevilleFormConnection(ctx, address, conn, dialer, choices, 0, false, connectTimeout)
}

func driveMinevilleFormConnection(ctx context.Context, address string, conn *minecraft.Conn, dialer minecraft.Dialer, choices []minevilleMenuChoice, startChoice int, childJoined bool, connectTimeout time.Duration) (outcome minevilleMenuOutcome, err error) {
	closeConnection := true
	defer func() {
		if closeConnection {
			err = errors.Join(err, conn.Close())
		}
	}()
	readCtx, cancelRead := context.WithCancel(ctx)
	defer cancelRead()
	messages := make(chan minevilleIncoming, 64)
	go func() {
		for {
			p, readErr := conn.ReadPacket()
			select {
			case messages <- minevilleIncoming{packet: p, err: readErr}:
			case <-readCtx.Done():
				return
			}
			if readErr != nil {
				return
			}
		}
	}()
	stopCloseOnCancel := context.AfterFunc(ctx, func() { _ = conn.CloseImmediately() })
	defer stopCloseOnCancel()

	var pending *packet.ModalFormRequest
	var pendingSince time.Time
	var settle *time.Timer
	var settleC <-chan time.Time
	initialWait := minevilleInitialWait
	if startChoice > 0 && startChoice == len(choices) {
		initialWait = minevilleChildMenuWait
	} else if startChoice > 0 {
		initialWait = minevilleMenuWait
	}
	menuTimer := time.NewTimer(initialWait)
	defer menuTimer.Stop()
	choiceIndex := startChoice
	lastRespondedForm := ""
	var inputTick uint64
	armSettle := func() {
		if settle != nil {
			if !settle.Stop() {
				select {
				case <-settle.C:
				default:
				}
			}
		}
		wait := minevilleMenuQuiet
		if elapsed := time.Since(pendingSince); elapsed+wait > minevilleMenuCoalesceMax {
			wait = minevilleMenuCoalesceMax - elapsed
		}
		if wait < 0 {
			wait = 0
		}
		settle = time.NewTimer(wait)
		settleC = settle.C
	}

	for {
		select {
		case <-ctx.Done():
			return outcome, ctx.Err()
		case <-menuTimer.C:
			if choiceIndex > 0 && choiceIndex == len(choices) {
				outcome.ChildJoined = childJoined
				outcome.ModeVisited = true
				outcome.NoFollowUp = !childJoined && !outcome.RegionVisited
				return outcome, nil
			}
			return outcome, errors.New("no Mineville server-selection form arrived after spawn")
		case <-settleC:
			settleC = nil
			if pending == nil {
				continue
			}
			form, parseErr := parseMinevilleMenuForm(pending)
			if parseErr != nil {
				return outcome, parseErr
			}
			if choiceIndex >= len(choices) {
				if form.Fingerprint != lastRespondedForm {
					outcome.Form = &form
					outcome.ChildJoined = childJoined
					outcome.ModeVisited = choiceIndex > 0
					return outcome, nil
				}
				pending = nil
				continue
			}
			choice := choices[choiceIndex]
			if form.Type != choice.FormType || form.Title != choice.FormTitle || form.Fingerprint != choice.FormFingerprint {
				return outcome, fmt.Errorf("the Mineville form changed before route %q. No response was sent", choice.Label)
			}
			optionIndex, findErr := findMinevilleMenuOption(form.Options, choice)
			if findErr != nil {
				return outcome, fmt.Errorf("find Mineville route %q: %w. No response was sent", choice.Label, findErr)
			}
			response := &packet.ModalFormResponse{FormID: pending.FormID, ResponseData: protocol.Option([]byte(strconv.Itoa(form.Options[optionIndex].Index)))}
			if err = conn.WritePacket(response); err != nil {
				return outcome, fmt.Errorf("send Mineville form response for %q: %w", choice.Label, err)
			}
			if err = conn.Flush(); err != nil {
				return outcome, fmt.Errorf("flush Mineville form response for %q: %w", choice.Label, err)
			}
			archiveLog("ROUTE", "Mineville selected current form option %d (%s)", form.Options[optionIndex].Index, choice.Label)
			choiceIndex++
			lastRespondedForm = form.Fingerprint
			pending = nil
			if !menuTimer.Stop() {
				select {
				case <-menuTimer.C:
				default:
				}
			}
			menuTimer.Reset(minevilleMenuWait)
		case message := <-messages:
			if message.err != nil {
				if isMinevilleReadTimeout(message.err) && choiceIndex > 0 && choiceIndex == len(choices) {
					outcome.ChildJoined = childJoined
					outcome.ModeVisited = true
					outcome.NoFollowUp = !childJoined && !outcome.RegionVisited
					return outcome, nil
				}
				return outcome, message.err
			}
			switch p := message.packet.(type) {
			case *packet.ModalFormRequest:
				if pending == nil {
					pendingSince = time.Now()
				}
				pending = p
				armSettle()
			case *packet.NetworkStackLatency:
				if p.NeedsResponse {
					if err = conn.WritePacket(&packet.NetworkStackLatency{Timestamp: p.Timestamp * 1000000, NeedsResponse: true}); err != nil {
						return outcome, err
					}
					if err = conn.Flush(); err != nil {
						return outcome, err
					}
				}
			case *packet.MovePlayer:
				gameData := conn.GameData()
				if choiceIndex > 0 && p.EntityRuntimeID == gameData.EntityRuntimeID && (p.Mode == packet.MoveModeTeleport || p.Mode == packet.MoveModeReset) {
					inputTick++
					if err = acknowledgeServerTeleport(conn, p, inputTick); err != nil {
						return outcome, err
					}
					outcome.ModeVisited = true
					outcome.RegionVisited = true
				}
			case *packet.Transfer:
				if err = validateLoopbackTransfer(p, address); err != nil {
					return outcome, err
				}
				cancelRead()
				stopCloseOnCancel()
				if err = conn.CloseImmediately(); err != nil {
					return outcome, fmt.Errorf("close Mineville parent connection after Transfer: %w", err)
				}
				closeConnection = false
				if err = waitMinevilleReconnect(ctx); err != nil {
					return outcome, err
				}
				childCtx, cancelChild := context.WithTimeout(ctx, connectTimeout+childConnectGrace)
				child, dialErr := dialLoopbackClient(childCtx, dialer, address)
				if dialErr != nil {
					cancelChild()
					return outcome, fmt.Errorf("reconnect to Mineville child through the local proxy: %w", dialErr)
				}
				if err = child.DoSpawnContext(childCtx); err != nil {
					cancelChild()
					return outcome, errors.Join(fmt.Errorf("complete Mineville child spawn: %w", err), child.Close())
				}
				cancelChild()
				childOutcome, childErr := driveMinevilleFormConnection(ctx, address, child, dialer, choices, choiceIndex, true, connectTimeout)
				return childOutcome, childErr
			}
		}
	}
}

func findMinevilleMenuOption(options []minevilleMenuOption, choice minevilleMenuChoice) (int, error) {
	matches := make([]int, 0, 1)
	for index, option := range options {
		if option.Fingerprint == choice.OptionFingerprint {
			matches = append(matches, index)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 && choice.Index >= 0 && choice.Index < len(options) && options[choice.Index].Fingerprint == choice.OptionFingerprint {
		return choice.Index, nil
	}
	labelMatches := make([]int, 0, 1)
	for index, option := range options {
		if strings.EqualFold(option.Label, choice.Label) {
			labelMatches = append(labelMatches, index)
		}
	}
	if len(labelMatches) == 1 {
		return labelMatches[0], nil
	}
	if len(matches) == 0 && len(labelMatches) == 0 {
		return 0, errors.New("the current form no longer contains the observed option")
	}
	return 0, errors.New("the current form option is ambiguous")
}

func isMinevilleReadTimeout(err error) bool {
	var networkErr net.Error
	return errors.As(err, &networkErr) && networkErr.Timeout()
}

func waitMinevilleReconnect(ctx context.Context) error {
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
