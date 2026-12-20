package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/terminal"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const (
	enchantedMaxSessions   = 128
	enchantedMaxDepth      = 8
	enchantedMaxButtons    = 64
	enchantedSessionWait   = 30 * time.Minute
	enchantedFormWait      = 60 * time.Second
	enchantedInitialDial   = 2 * time.Minute
	enchantedCloseWait     = 3 * time.Minute
	enchantedClientStop    = 30 * time.Second
	enchantedSpawnAckGrace = 250 * time.Millisecond
)

type menuChoice struct {
	FormFingerprint           string
	FormNavigationFingerprint string
	ButtonFingerprint         string
	Index                     int
	Label                     string
}

type enchantedForm struct {
	Type                  string       `json:"type"`
	Title                 string       `json:"title"`
	Content               string       `json:"content"`
	Buttons               []menuButton `json:"buttons"`
	Fingerprint           string       `json:"-"`
	NavigationFingerprint string       `json:"-"`
}

type menuButton struct {
	Text        string `json:"text"`
	Fingerprint string `json:"-"`
	Label       string `json:"-"`
	Identifier  string `json:"-"`
}

type enchantedOutcome struct {
	Menu          *enchantedForm
	MinevilleForm *minevilleMenuForm
	ChildJoined   bool
	ModeVisited   bool
	RegionVisited bool
	NoFollowUp    bool
}

func isEnchantedTarget(target string) bool {
	name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(target), "experience:"))
	return strings.EqualFold(name, "Enchanted [Skyblock]")
}

func fetchEnchanted(binary, tempRoot, output, target string, connectTimeout time.Duration) ([]result, error) {
	completedPaths, err := completedEnchantedChildPaths(output)
	if err != nil {
		return nil, fmt.Errorf("read existing Enchanted archive index: %w", err)
	}
	type workItem struct {
		choices []menuChoice
	}
	queue := []workItem{{}}
	seenPaths := map[string]struct{}{"": {}}
	var saved []result
	var failures []string

	for sessionNumber := 0; len(queue) > 0; sessionNumber++ {
		if sessionNumber >= enchantedMaxSessions {
			failures = append(failures, fmt.Sprintf("Enchanted menu traversal reached the %d-session safety limit", enchantedMaxSessions))
			break
		}
		work := queue[0]
		queue = queue[1:]
		pathLabel := menuPathLabel(work.choices)
		if len(work.choices) > 0 {
			if _, ok := completedPaths[pathLabel]; ok {
				archiveLog("SKIP", "Skipping already completed Enchanted child path %s", pathLabel)
				continue
			}
		}
		captureParent := filepath.Join(tempRoot, fmt.Sprintf("enchanted-%03d", sessionNumber+1))
		archiveLog("ROUTE", "Enchanted menu session %d, path %s", sessionNumber+1, pathLabel)
		captureDir, outcome, runErr := runEnchantedMenuSession(context.Background(), binary, captureParent, target, connectTimeout, work.choices)
		if captureDir == "" {
			failures = append(failures, fmt.Sprintf("path %s: %v", pathLabel, runErr))
			continue
		}
		packs, importErr := importCaptureWithNavigation(binary, captureDir, output, pathLabel, true)
		saved = append(saved, packs...)
		if importErr != nil {
			failures = append(failures, fmt.Sprintf("path %s: import capture: %v", pathLabel, importErr))
			continue
		}
		childReached := outcome.ChildJoined
		for _, pack := range packs {
			if pack.Hop > 1 && pathLabel != "" {
				completedPaths[pathLabel] = struct{}{}
			}
		}
		if runErr != nil {
			failures = append(failures, fmt.Sprintf("path %s: %v", pathLabel, runErr))
			continue
		}
		if childReached {
			archiveLog("READY", "Enchanted child server reached after %s", pathLabel)
			continue
		}
		if outcome.NoFollowUp {
			archiveLog("WARN", "The selected entry on Enchanted path %s produced no follow-up form or transfer", pathLabel)
			continue
		}
		if outcome.Menu == nil {
			failures = append(failures, fmt.Sprintf("On path %s, no menu or child transfer was observed", pathLabel))
			continue
		}
		if !strings.EqualFold(outcome.Menu.Type, "form") {
			failures = append(failures, fmt.Sprintf("On path %s, traversal stopped at unsupported %q form", pathLabel, outcome.Menu.Type))
			continue
		}
		if len(outcome.Menu.Buttons) > enchantedMaxButtons {
			failures = append(failures, fmt.Sprintf("On path %s, the menu has %d buttons, above the %d-button safety limit", pathLabel, len(outcome.Menu.Buttons), enchantedMaxButtons))
			continue
		}
		if len(work.choices) >= enchantedMaxDepth {
			failures = append(failures, fmt.Sprintf("On path %s, menu depth reached the %d-level safety limit", pathLabel, enchantedMaxDepth))
			continue
		}
		if formSeenInPath(work.choices, outcome.Menu.NavigationFingerprint) {
			archiveLog("SKIP", "Skipping repeated Enchanted menu at %s", pathLabel)
			continue
		}

		for index, button := range outcome.Menu.Buttons {
			if !explorableEnchantedButton(button.Label) {
				archiveLog("SKIP", "Skipping non-game menu option %d at %s", index, pathLabel)
				continue
			}
			next := append([]menuChoice(nil), work.choices...)
			next = append(next, menuChoice{
				FormFingerprint:           outcome.Menu.Fingerprint,
				FormNavigationFingerprint: outcome.Menu.NavigationFingerprint,
				ButtonFingerprint:         button.Fingerprint,
				Index:                     index,
				Label:                     button.Label,
			})
			key := menuPathKey(next)
			if _, ok := seenPaths[key]; ok {
				continue
			}
			seenPaths[key] = struct{}{}
			queue = append(queue, workItem{choices: next})
		}
	}

	if len(failures) > 0 {
		return saved, fmt.Errorf("the Enchanted traversal is incomplete. %s", strings.Join(failures, " | "))
	}
	return saved, nil
}

func completedEnchantedChildPaths(output string) (map[string]struct{}, error) {
	completed := make(map[string]struct{})
	file, err := os.Open(filepath.Join(output, "Enchanted", "archive-index.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return completed, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64<<10), maxLine)
	for scanner.Scan() {
		var row struct {
			Hop            int    `json:"hop"`
			ExperiencePath string `json:"experience_path"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("decode Enchanted archive index row: %w", err)
		}
		if row.Hop > 1 && row.ExperiencePath != "" {
			completed[row.ExperiencePath] = struct{}{}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return completed, nil
}

func runEnchantedMenuSession(parent context.Context, binary, captureParent, target string, connectTimeout time.Duration, choices []menuChoice) (string, enchantedOutcome, error) {
	return runArchiveSession(parent, binary, captureParent, target, connectTimeout, func(ctx context.Context, address string, cache minecraft.ResourcePackCache) (enchantedOutcome, error) {
		return driveEnchantedMenuClient(ctx, address, choices, cache, connectTimeout)
	})
}

func runArchiveSession(parent context.Context, binary, captureParent, target string, connectTimeout time.Duration, drive func(context.Context, string, minecraft.ResourcePackCache) (enchantedOutcome, error)) (string, enchantedOutcome, error) {
	if err := validateFetchConnectTimeout(connectTimeout); err != nil {
		return "", enchantedOutcome{}, err
	}
	if err := os.MkdirAll(captureParent, 0o700); err != nil {
		return "", enchantedOutcome{}, fmt.Errorf("create capture folder: %w", err)
	}
	listenAddr, err := reserveLoopbackUDPAddress()
	if err != nil {
		return "", enchantedOutcome{}, err
	}

	ctx, cancel := context.WithTimeout(parent, enchantedSessionWait)
	defer cancel()
	// #nosec G204 -- the operator selects the proxy executable and the arguments are passed without a shell.
	cmd := exec.CommandContext(ctx, binary,
		"run", "--listen", listenAddr, "--upstream", target, "--auth", "device",
		"--allow-unauthenticated-client", "--follow-transfers", "--decrypt-resource-packs", "--connect-timeout", connectTimeout.String(), "--capture-root", captureParent,
	)
	cmd.Stdin = os.Stdin
	reader, writer, err := os.Pipe()
	if err != nil {
		return "", enchantedOutcome{}, fmt.Errorf("create Bedrock Engineering Suite output pipe: %w", err)
	}
	cmd.Stdout, cmd.Stderr = writer, writer
	if err := cmd.Start(); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		return "", enchantedOutcome{}, fmt.Errorf("start Bedrock Engineering Suite: %w", err)
	}
	_ = writer.Close()

	ready := make(chan struct{}, 1)
	outputDone := make(chan struct{})
	go func() {
		defer close(outputDone)
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 4096), 1<<20)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Println(terminal.SingleLine(line))
			if strings.Contains(line, "Listening on ") {
				select {
				case ready <- struct{}{}:
				default:
				}
			}
		}
		_ = reader.Close()
	}()
	processDone := make(chan struct{})
	var processErr error
	go func() {
		processErr = cmd.Wait()
		close(processDone)
	}()

	readyTimer := time.NewTimer(2 * time.Minute)
	select {
	case <-ready:
		readyTimer.Stop()
	case <-processDone:
		readyTimer.Stop()
		<-outputDone
		return firstCapture(captureParent), enchantedOutcome{}, errors.Join(errors.New("bedrock engineering suite stopped before listening"), processErr)
	case <-readyTimer.C:
		cancel()
		<-processDone
		<-outputDone
		return firstCapture(captureParent), enchantedOutcome{}, errors.New("bedrock engineering suite did not start its loopback listener within 2 minutes")
	case <-ctx.Done():
		cancel()
		<-processDone
		<-outputDone
		return firstCapture(captureParent), enchantedOutcome{}, ctx.Err()
	}

	type clientResult struct {
		outcome enchantedOutcome
		err     error
	}
	driveCtx, cancelDrive := context.WithCancel(ctx)
	clientDone := make(chan clientResult, 1)
	go func() {
		cache := minecraft.DirResourcePackCache{Dir: filepath.Join(filepath.Dir(captureParent), "client-pack-cache")}
		outcome, err := drive(driveCtx, listenAddr, cache)
		clientDone <- clientResult{outcome: outcome, err: err}
	}()

	var outcome enchantedOutcome
	var clientErr error
	select {
	case result := <-clientDone:
		outcome, clientErr = result.outcome, result.err
	case <-processDone:
		select {
		case result := <-clientDone:
			outcome, clientErr = result.outcome, result.err
		case <-time.After(200 * time.Millisecond):
			cancelDrive()
			select {
			case result := <-clientDone:
				outcome, clientErr = result.outcome, result.err
			case <-time.After(enchantedClientStop):
				clientErr = errors.New("local archive client did not stop after Bedrock Engineering Suite exited")
			}
		}
	case <-ctx.Done():
		cancelDrive()
		clientErr = ctx.Err()
	}
	cancelDrive()

	select {
	case <-processDone:
	case <-time.After(enchantedCloseWait):
		cancel()
		<-processDone
		if clientErr == nil {
			clientErr = errors.New("bedrock engineering suite did not close after the local archive client disconnected")
		}
	}
	<-outputDone
	captureDir := firstCapture(captureParent)
	if captureDir == "" {
		return "", outcome, errors.Join(clientErr, fmt.Errorf("no capture was created under %s", captureParent))
	}
	if processErr != nil {
		clientErr = errors.Join(clientErr, fmt.Errorf("bedrock engineering suite exited with an error: %w", processErr))
	}
	return captureDir, outcome, clientErr
}

func driveEnchantedMenuClient(ctx context.Context, listenAddr string, choices []menuChoice, cache minecraft.ResourcePackCache, connectTimeout time.Duration) (enchantedOutcome, error) {
	dialer := minecraft.Dialer{
		Protocol:                   minecraft.DefaultProtocol,
		IdentityData:               login.IdentityData{DisplayName: "PackArchive"},
		DownloadResourcePack:       func(_ uuid.UUID, _ string, _, _ int) bool { return true },
		DisconnectOnUnknownPackets: false,
		DisconnectOnInvalidPackets: false,
		SkipPing:                   true,
		ResourcePackCache:          cache,
	}
	initialDialCtx, cancelInitialDial := context.WithTimeout(ctx, enchantedInitialDial)
	conn, err := dialLoopbackClient(initialDialCtx, dialer, listenAddr)
	cancelInitialDial()
	if err != nil {
		return enchantedOutcome{}, fmt.Errorf("connect archive client to Bedrock Engineering Suite: %w", err)
	}
	// Reconnect as the same client instead of generating new device defaults.
	dialer.ClientData = conn.ClientData()
	connectionDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.CloseImmediately()
		case <-connectionDone:
		}
	}()
	defer close(connectionDone)
	defer func() { _ = conn.Close() }()

	choiceIndex := 0
	for packetCount := 0; packetCount < 20000; packetCount++ {
		if err := conn.SetReadDeadline(time.Now().Add(enchantedFormWait)); err != nil {
			return enchantedOutcome{}, fmt.Errorf("set local client read deadline: %w", err)
		}
		pk, err := conn.ReadPacket()
		if err != nil {
			if len(choices) > 0 && isEnchantedNoFollowUp(ctx, err, choiceIndex, len(choices)) {
				archiveLog("WARN", "Enchanted menu entry %q produced no follow-up within %s", choices[len(choices)-1].Label, enchantedFormWait)
				return enchantedOutcome{NoFollowUp: true}, nil
			}
			return enchantedOutcome{}, fmt.Errorf("wait for Enchanted menu or transfer: %w", err)
		}
		switch pk := pk.(type) {
		case *packet.ModalFormRequest:
			form, err := parseEnchantedForm(pk)
			if err != nil {
				return enchantedOutcome{}, err
			}
			if choiceIndex >= len(choices) {
				return enchantedOutcome{Menu: &form}, nil
			}
			if !strings.EqualFold(form.Type, "form") {
				return enchantedOutcome{}, fmt.Errorf("refusing to automate unsupported %q form", form.Type)
			}
			choice := choices[choiceIndex]
			if form.Fingerprint != choice.FormFingerprint {
				return enchantedOutcome{}, fmt.Errorf("the Enchanted menu changed before choice %q. No response was sent", choice.Label)
			}
			buttonIndex, err := findEnchantedButton(form.Buttons, choice.ButtonFingerprint, choice.Label, choice.Index)
			if err != nil {
				return enchantedOutcome{}, fmt.Errorf("find Enchanted menu choice %q: %w. No response was sent", choice.Label, err)
			}
			button := form.Buttons[buttonIndex]
			if !explorableEnchantedButton(button.Label) {
				return enchantedOutcome{}, fmt.Errorf("the Enchanted menu button %q is not an eligible game choice. No response was sent", choice.Label)
			}
			response := &packet.ModalFormResponse{
				FormID:       pk.FormID,
				ResponseData: protocol.Option([]byte(strconv.Itoa(buttonIndex))),
			}
			if err := conn.WritePacket(response); err != nil {
				return enchantedOutcome{}, fmt.Errorf("send Enchanted menu response for %q: %w", button.Label, err)
			}
			if err := conn.Flush(); err != nil {
				return enchantedOutcome{}, fmt.Errorf("flush Enchanted menu response for %q: %w", button.Label, err)
			}
			archiveLog("ROUTE", "Selected Enchanted menu option %d (%s)", buttonIndex, button.Label)
			choiceIndex++
		case *packet.Transfer:
			if choiceIndex == 0 || choiceIndex != len(choices) {
				return enchantedOutcome{}, errors.New("the Enchanted server sent a transfer before the selected menu path was fully consumed")
			}
			if err := validateLoopbackTransfer(pk, listenAddr); err != nil {
				return enchantedOutcome{}, err
			}
			_ = conn.CloseImmediately()
			reconnectDialer := dialer
			reconnectDialer.SkipPing = true
			timer := time.NewTimer(250 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return enchantedOutcome{}, ctx.Err()
			case <-timer.C:
			}
			reconnectCtx, cancel := context.WithTimeout(ctx, connectTimeout+childConnectGrace)
			archiveLog("ROUTE", "Reconnecting to the Enchanted child server through the local proxy.")
			child, err := dialLoopbackClient(reconnectCtx, reconnectDialer, listenAddr)
			if err != nil {
				cancel()
				return enchantedOutcome{}, fmt.Errorf("reconnect to the local proxy after Enchanted Transfer: %w", err)
			}
			if err := child.DoSpawnContext(reconnectCtx); err != nil {
				cancel()
				_ = child.CloseImmediately()
				return enchantedOutcome{}, fmt.Errorf("complete Enchanted child spawn: %w", err)
			}
			grace := time.NewTimer(enchantedSpawnAckGrace)
			select {
			case <-reconnectCtx.Done():
				grace.Stop()
				cancel()
				_ = child.CloseImmediately()
				return enchantedOutcome{}, reconnectCtx.Err()
			case <-grace.C:
			}
			cancel()
			// The bounded grace lets the listener consume the reliable spawn
			// acknowledgement. Then release the disposable client without waiting
			// for a RakNet close acknowledgement from a streaming server.
			if err := child.CloseImmediately(); err != nil {
				return enchantedOutcome{}, fmt.Errorf("close completed Enchanted child session: %w", err)
			}
			return enchantedOutcome{ChildJoined: true}, nil
		}
	}
	return enchantedOutcome{}, errors.New("the Enchanted server sent too many packets without a menu or transfer")
}

func isEnchantedNoFollowUp(ctx context.Context, err error, choiceIndex, choiceCount int) bool {
	return ctx.Err() == nil && choiceIndex > 0 && choiceIndex == choiceCount && errors.Is(err, context.DeadlineExceeded)
}

func dialLoopbackClient(ctx context.Context, dialer minecraft.Dialer, address string) (*minecraft.Conn, error) {
	return dialer.DialContext(ctx, "raknet", address)
}

func validateLoopbackTransfer(transfer *packet.Transfer, listenAddr string) error {
	host, portText, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return fmt.Errorf("parse loopback listener address: %w", err)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return fmt.Errorf("parse loopback listener port: %w", err)
	}
	transferIP := net.ParseIP(strings.Trim(transfer.Address, "[]"))
	listenerIP := net.ParseIP(host)
	if transferIP == nil || listenerIP == nil || !transferIP.IsLoopback() || !listenerIP.IsLoopback() || uint64(transfer.Port) != port {
		return fmt.Errorf("bedrock engineering suite returned a Transfer outside the expected loopback listener")
	}
	return nil
}

func parseEnchantedForm(request *packet.ModalFormRequest) (enchantedForm, error) {
	var form enchantedForm
	if err := json.Unmarshal(request.FormData, &form); err != nil {
		return form, fmt.Errorf("decode Enchanted modal form: %w", err)
	}
	for i := range form.Buttons {
		form.Buttons[i].Fingerprint = digestText(stableButtonText(form.Buttons[i].Text))
		form.Buttons[i].Label = visibleButtonLabel(form.Buttons[i].Text)
		form.Buttons[i].Identifier = stableMenuButtonID(form.Buttons[i].Text)
		if form.Buttons[i].Identifier != "" {
			form.Buttons[i].Label += " [" + form.Buttons[i].Identifier + "]"
		}
	}
	buttonFingerprints := make([]string, len(form.Buttons))
	for i := range form.Buttons {
		buttonFingerprints[i] = form.Buttons[i].Fingerprint
	}
	canonical, err := json.Marshal(struct {
		Type    string   `json:"type"`
		Title   string   `json:"title"`
		Content string   `json:"content"`
		Buttons []string `json:"buttons"`
	}{form.Type, form.Title, form.Content, buttonFingerprints})
	if err != nil {
		return form, fmt.Errorf("fingerprint Enchanted menu: %w", err)
	}
	form.Fingerprint = digestText(string(canonical))
	navigation, err := json.Marshal(struct {
		Type    string   `json:"type"`
		Content string   `json:"content"`
		Buttons []string `json:"buttons"`
	}{form.Type, form.Content, buttonFingerprints})
	if err != nil {
		return form, fmt.Errorf("fingerprint Enchanted menu navigation state: %w", err)
	}
	form.NavigationFingerprint = digestText(string(navigation))
	return form, nil
}

func visibleButtonLabel(text string) string {
	for _, part := range strings.Split(text, "\t") {
		clean := cleanButtonText(part)
		if clean == "" || strings.Contains(strings.ToLower(clean), "click to play") || isNumericMenuValue(clean) || looksLikeInternalMenuID(clean) {
			continue
		}
		if strings.Contains(clean, "_") && !strings.Contains(clean, " ") {
			continue
		}
		return clean
	}
	return ""
}

func stableButtonText(text string) string {
	parts := strings.Split(text, "\t")
	stable := make([]string, 0, len(parts))
	for _, part := range parts {
		clean := cleanButtonText(part)
		if clean == "" || isNumericMenuValue(clean) || strings.Contains(strings.ToLower(clean), "click to play") {
			continue
		}
		stable = append(stable, clean)
	}
	return strings.Join(stable, "\t")
}

func cleanButtonText(text string) string {
	var cleanText strings.Builder
	textRunes := []rune(text)
	for i := 0; i < len(textRunes); i++ {
		r := textRunes[i]
		if r == '\u00a7' {
			if i+1 < len(textRunes) {
				i++
			}
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		cleanText.WriteRune(r)
	}
	return strings.TrimSpace(cleanText.String())
}

func stableMenuButtonID(text string) string {
	for _, part := range strings.Split(text, "\t") {
		clean := cleanButtonText(part)
		if looksLikeInternalMenuID(clean) && strings.Contains(clean, "-") {
			return clean
		}
	}
	return ""
}

func looksLikeInternalMenuID(value string) bool {
	if value == "" || strings.ContainsAny(value, " \t") {
		return false
	}
	if strings.Contains(value, "_") {
		return true
	}
	if !strings.Contains(value, "-") || strings.ToUpper(value) != value {
		return false
	}
	hasLetter, hasDigit := false, false
	for _, r := range value {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case r == '-':
		default:
			return false
		}
	}
	return hasLetter && hasDigit
}

func isNumericMenuValue(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func findEnchantedButton(buttons []menuButton, fingerprint, label string, previousIndex int) (int, error) {
	matches := make([]int, 0, 1)
	for index, button := range buttons {
		if button.Fingerprint == fingerprint {
			matches = append(matches, index)
		}
	}
	switch len(matches) {
	case 0:
		labelMatches := make([]int, 0, 1)
		for index, button := range buttons {
			if sameEnchantedButtonLabel(button.Label, label) {
				labelMatches = append(labelMatches, index)
			}
		}
		switch len(labelMatches) {
		case 1:
			return labelMatches[0], nil
		case 0:
			return 0, errors.New("the stable button identity and current label are no longer present")
		default:
			return 0, errors.New("the current Enchanted button label is ambiguous")
		}
	case 1:
		return matches[0], nil
	default:
		if previousIndex >= 0 && previousIndex < len(buttons) && buttons[previousIndex].Fingerprint == fingerprint {
			return previousIndex, nil
		}
		return 0, errors.New("the stable button identity is ambiguous")
	}
}

func sameEnchantedButtonLabel(current, wanted string) bool {
	stripIdentifier := func(value string) string {
		if index := strings.LastIndex(value, " ["); index >= 0 && strings.HasSuffix(value, "]") {
			value = value[:index]
		}
		return strings.TrimSpace(value)
	}
	return strings.EqualFold(stripIdentifier(current), stripIdentifier(wanted))
}

func explorableEnchantedButton(label string) bool {
	value := strings.ToLower(strings.TrimSpace(label))
	if value == "" {
		return false
	}
	for _, blocked := range []string{"check out", "checkout", "shop", "store", "purchase", "buy now", "donate", "website", "back"} {
		if value == blocked || strings.Contains(value, blocked) {
			return false
		}
	}
	return true
}

func digestText(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func formSeenInPath(choices []menuChoice, fingerprint string) bool {
	for _, choice := range choices {
		if choice.FormNavigationFingerprint == fingerprint {
			return true
		}
	}
	return false
}

func menuPathKey(choices []menuChoice) string {
	parts := make([]string, len(choices))
	for i, choice := range choices {
		parts[i] = choice.FormFingerprint + ":" + strconv.Itoa(choice.Index)
	}
	return strings.Join(parts, "/")
}

func menuPathLabel(choices []menuChoice) string {
	if len(choices) == 0 {
		return "Hub"
	}
	parts := make([]string, len(choices))
	for i, choice := range choices {
		parts[i] = choice.Label
	}
	return strings.Join(parts, " > ")
}

func reserveLoopbackUDPAddress() (string, error) {
	listener, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		return "", fmt.Errorf("reserve loopback UDP port: %w", err)
	}
	address := listener.LocalAddr().String()
	if err := listener.Close(); err != nil {
		return "", fmt.Errorf("release reserved loopback UDP port: %w", err)
	}
	return address, nil
}

func firstCapture(root string) string {
	captures, err := filepath.Glob(filepath.Join(root, "session-*"))
	if err != nil || len(captures) != 1 {
		return ""
	}
	return captures[0]
}
