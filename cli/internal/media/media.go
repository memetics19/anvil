// Package media is anvil media: find a movie or a series, add it so Radarr or Sonarr
// downloads it, follow the downloads, and delete it again. The addresses and API keys come from
// scripts/media-env.sh (site dict and Vault) through a pipe. They are never printed.
package media

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/memetics19/anvil/cli/internal/app"
	"github.com/memetics19/anvil/cli/internal/repo"
)

func init() {
	app.Register(app.Command{Name: "media", Summary: "search, download, follow and delete movies and series (Radarr, Sonarr)", Usage: mediaUsage, Run: cmdMedia, Order: 50})
}

const mediaUsage = `usage: anvil media <command> [flags]

Movies go through Radarr, series (--tv) through Sonarr. Both search the indexers and hand
the download to qBittorrent. The addresses and API keys come from Vault
(scripts/media-env.sh) and are never printed.

  search <title> [--tv]       list what matches, and what is already in the library
  get <title> [--tv]          add it and start the download. Asks which one when several
                              match. <title> can be a db id for one exact result and no title
                              search: tmdb:ID or imdb:ttID for a movie, tvdb:ID with --tv for
                              a series. The id is in the page URL on themoviedb.org, imdb.com
                              or thetvdb.com.
      --pick N                take match N of the list without asking
      --season N              for a series, get only season N (asks when not given; "all"
                              at the prompt gets every season). When Sonarr finds no
                              release it takes, anvil searches wider through Prowlarr
                              (more phrasings, season packs at 1080p or 4K) and hands
                              the best one to Sonarr under a name it can parse. A movie
                              gets the same from Radarr.
      --episode N             for a series, get only episode N of --season (needs both);
                              monitors and searches just that one episode, not the season
      --quality NAME          quality profile (default 1080p+, the one role arr_stack keeps:
                              1080p and 4K, never 720p. Else HD-1080p, else the first)
      --yes                   do not ask before adding when the disk is nearly full
  delete <title> [--tv]       remove it from the library with its files, and stop its
                              downloads. Asks which one when several match, then asks
                              before it deletes.
      --pick N                take match N of the list without asking
      --keep-files            remove it from Radarr or Sonarr only, the files stay
      --yes                   do not ask before deleting
  status [--watch]            downloads in progress, what is still searched for, and the
                              free space. --watch refreshes every 10 seconds.
  unstick [--yes]             remove the stalled, failed or import-blocked downloads,
                              blocklist those releases so they are not grabbed again, and
                              search afresh. Healthy downloads are left alone.
`

// mediaLowSpace is the free space under which get asks before adding.
const mediaLowSpace = 15 << 30

type arrEndpoint struct {
	URL string `json:"url"`
	Key string `json:"key"`
}

type mediaConfig struct {
	Radarr arrEndpoint `json:"radarr"`
	Sonarr arrEndpoint `json:"sonarr"`
	// Prowlarr is for the wider season search. Empty: none.
	Prowlarr arrEndpoint `json:"prowlarr"`
}

// mediaEnv returns the endpoints. Tests replace it.
var mediaEnv = func(a *app.App) (mediaConfig, error) {
	root, err := repo.Root(a)
	if err != nil {
		return mediaConfig{}, err
	}
	var out, errOut bytes.Buffer
	cmd := exec.Command("bash", "scripts/media-env.sh")
	cmd.Dir, cmd.Env = root, a.Env
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		// stderr carries only reasons (env.sh warnings, media-env's own), never a key: the
		// keys go to stdout only.
		msg := strings.TrimSpace(errOut.String())
		if msg == "" {
			msg = err.Error()
		}
		return mediaConfig{}, errors.New(msg)
	}
	var c mediaConfig
	if err := json.Unmarshal(out.Bytes(), &c); err != nil {
		return mediaConfig{}, fmt.Errorf("scripts/media-env.sh did not print the endpoints: %v", err)
	}
	return c, nil
}

// arr is one Radarr or Sonarr instance.
type arr struct {
	ep     arrEndpoint
	client *http.Client
	tv     bool
}

func (c arr) name() string {
	if c.tv {
		return "Sonarr"
	}
	return "Radarr"
}

// kind is the API's word for the library items: movie or series.
func (c arr) kind() string {
	if c.tv {
		return "series"
	}
	return "movie"
}

func (c arr) do(method, path string, body, into any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, strings.TrimRight(c.ep.URL, "/")+"/api/v3/"+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.ep.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		// The URL holds no key: the key is only in the header.
		return fmt.Errorf("%s: %v", c.name(), err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s: %s %s returned %d: %s", c.name(), method, strings.SplitN(path, "?", 2)[0], resp.StatusCode, arrError(data))
	}
	if into != nil {
		if err := json.Unmarshal(data, into); err != nil {
			return fmt.Errorf("%s: unexpected answer to %s: %v", c.name(), path, err)
		}
	}
	return nil
}

// arrError picks the readable message out of an error answer.
func arrError(data []byte) string {
	var list []struct {
		ErrorMessage string `json:"errorMessage"`
	}
	if json.Unmarshal(data, &list) == nil && len(list) > 0 && list[0].ErrorMessage != "" {
		return list[0].ErrorMessage
	}
	var one struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &one) == nil && one.Message != "" {
		return one.Message
	}
	s := strings.TrimSpace(string(data))
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

// item is a lookup result. Raw keeps the whole object, which is what the add call takes.
type item struct {
	Title    string `json:"title"`
	Year     int    `json:"year"`
	ID       int    `json:"id"`
	Overview string `json:"overview"`
	HasFile  bool   `json:"hasFile"`
	Network  string `json:"network"`
	Seasons  []any  `json:"seasons"`
	Stats    *struct {
		EpisodeFileCount int `json:"episodeFileCount"`
		EpisodeCount     int `json:"episodeCount"`
	} `json:"statistics"`
	Raw map[string]any `json:"-"`
}

func (c arr) lookup(term string) ([]item, error) {
	var raw []map[string]any
	if err := c.do("GET", c.kind()+"/lookup?term="+url.QueryEscape(term), nil, &raw); err != nil {
		return nil, err
	}
	items := make([]item, 0, len(raw))
	for _, r := range raw {
		b, _ := json.Marshal(r)
		var it item
		_ = json.Unmarshal(b, &it)
		it.Raw = r
		items = append(items, it)
	}
	return items, nil
}

func (it item) label() string {
	// Sonarr names some series with their year already: "The Body (2026)".
	if it.Year > 0 && !strings.HasSuffix(it.Title, fmt.Sprintf("(%d)", it.Year)) {
		return fmt.Sprintf("%s (%d)", it.Title, it.Year)
	}
	return it.Title
}

func (c arr) state(it item) string {
	switch {
	case it.ID == 0:
		return ""
	case !c.tv && it.HasFile:
		return "in the library"
	case !c.tv:
		return "added, no file yet"
	case it.Stats != nil && it.Stats.EpisodeCount > 0:
		return fmt.Sprintf("in the library, %d/%d episodes", it.Stats.EpisodeFileCount, it.Stats.EpisodeCount)
	default:
		return "in the library"
	}
}

type mediaOpts struct {
	tv, yes, watch bool
	keepFiles      bool
	pick           int
	season         int
	episode        int
	quality        string
	prowlarr       arrEndpoint
}

func cmdMedia(a *app.App, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(a.Stderr, mediaUsage)
		return 2
	}
	sub, rest := args[0], args[1:]
	var o mediaOpts
	fs := flag.NewFlagSet("media "+sub, flag.ContinueOnError)
	switch sub {
	case "search":
		fs.BoolVar(&o.tv, "tv", false, "")
	case "get":
		fs.BoolVar(&o.tv, "tv", false, "")
		fs.BoolVar(&o.yes, "yes", false, "")
		fs.IntVar(&o.pick, "pick", 0, "")
		fs.IntVar(&o.season, "season", 0, "")
		fs.IntVar(&o.episode, "episode", 0, "")
		fs.StringVar(&o.quality, "quality", "", "")
	case "delete":
		fs.BoolVar(&o.tv, "tv", false, "")
		fs.BoolVar(&o.yes, "yes", false, "")
		fs.IntVar(&o.pick, "pick", 0, "")
		fs.BoolVar(&o.keepFiles, "keep-files", false, "")
	case "status":
		fs.BoolVar(&o.watch, "watch", false, "")
	case "unstick":
		fs.BoolVar(&o.yes, "yes", false, "")
	case "help", "-h", "--help":
		fmt.Fprint(a.Stdout, mediaUsage)
		return 0
	default:
		fmt.Fprintf(a.Stderr, "anvil: media: unknown command %q\n%s", sub, mediaUsage)
		return 2
	}
	pos, code, ok := a.Flags(fs, mediaUsage, interleave(rest))
	if !ok {
		return code
	}
	term := strings.TrimSpace(strings.Join(pos, " "))
	noTitle := sub == "status" || sub == "unstick"
	if !noTitle && term == "" {
		fmt.Fprintf(a.Stderr, "anvil: media %s needs a title\n", sub)
		return 2
	}
	if noTitle && term != "" {
		fmt.Fprintf(a.Stderr, "anvil: media %s takes no title\n", sub)
		return 2
	}
	// An episode belongs to a season of a series: --episode needs --tv and an explicit --season.
	if o.episode != 0 {
		switch {
		case !o.tv:
			fmt.Fprintln(a.Stderr, "anvil: media: --episode is for a series; add --tv")
			return 2
		case o.season <= 0:
			fmt.Fprintln(a.Stderr, "anvil: media: --episode needs --season N (an episode belongs to a season)")
			return 2
		case o.episode < 1:
			fmt.Fprintln(a.Stderr, "anvil: media: --episode N must be 1 or more")
			return 2
		}
	}

	cfg, err := mediaEnv(a)
	if err != nil {
		fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
		if msg := err.Error(); strings.Contains(msg, "Vault") && strings.Contains(msg, "unreachable") {
			fmt.Fprintln(a.Stderr, "anvil media reads the API keys from Vault, so Vault must answer: be at home or on the VPN\n"+
				"(docs/cli.md, No route to host on macOS, also covers a lab alias left on the Wi-Fi).")
		}
		return 1
	}
	client := &http.Client{Timeout: 30 * time.Second}
	radarr := arr{ep: cfg.Radarr, client: client}
	sonarr := arr{ep: cfg.Sonarr, client: client, tv: true}
	c := radarr
	if o.tv {
		c = sonarr
	}
	o.prowlarr = cfg.Prowlarr
	switch sub {
	case "search":
		return mediaSearch(a, c, term)
	case "get":
		return mediaGet(a, c, term, o)
	case "delete":
		return mediaDelete(a, c, term, o)
	case "unstick":
		return mediaUnstick(a, radarr, sonarr, o)
	default:
		return mediaStatus(a, radarr, sonarr, o.watch)
	}
}

// interleave puts flags before the title, so `get dune --tv` works like `get --tv dune`.
func interleave(args []string) []string {
	var flags, words []string
	for i := 0; i < len(args); i++ {
		s := args[i]
		if strings.HasPrefix(s, "-") {
			flags = append(flags, s)
			if (s == "--pick" || s == "-pick" || s == "--season" || s == "-season" || s == "--episode" || s == "-episode" || s == "--quality" || s == "-quality") && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		words = append(words, s)
	}
	return append(flags, words...)
}

const mediaListMax = 10

func mediaList(a *app.App, c arr, items []item) {
	for i, it := range items {
		if i == mediaListMax {
			fmt.Fprintf(a.Stdout, "  ... %d more: make the title more precise\n", len(items)-mediaListMax)
			break
		}
		extra := c.state(it)
		if extra != "" {
			extra = "  [" + extra + "]"
		}
		fmt.Fprintf(a.Stdout, "%3d. %s%s\n", i+1, it.label(), extra)
		if ov := oneLine(it.Overview, 100); ov != "" {
			fmt.Fprintf(a.Stdout, "     %s\n", ov)
		}
	}
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	return s
}

func mediaSearch(a *app.App, c arr, term string) int {
	items, err := c.lookup(term)
	if err != nil {
		fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
		return 1
	}
	if len(items) == 0 {
		fmt.Fprintf(a.Stdout, "No %s matches %q.\n", c.kind(), term)
		return 0
	}
	mediaList(a, c, items)
	return 0
}

func mediaGet(a *app.App, c arr, term string, o mediaOpts) int {
	items, err := c.lookup(term)
	if err != nil {
		fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
		return 1
	}
	if len(items) == 0 {
		fmt.Fprintf(a.Stdout, "No %s matches %q.\n", c.kind(), term)
		return 1
	}
	if len(items) > mediaListMax {
		items = items[:mediaListMax]
	}
	choice := o.pick
	switch {
	case choice > 0:
		if choice > len(items) {
			fmt.Fprintf(a.Stderr, "anvil: media: --pick %d, but there are %d matches\n", choice, len(items))
			return 2
		}
	case len(items) == 1:
		choice = 1
	default:
		mediaList(a, c, items)
		fmt.Fprintf(a.Stdout, "Which one? [1-%d] ", len(items))
		ans, ok := app.ReadLine(a.Stdin)
		n, err := strconv.Atoi(ans)
		if !ok || err != nil || n < 1 || n > len(items) {
			fmt.Fprintln(a.Stdout, "\nNothing added.")
			return 1
		}
		choice = n
	}
	it := items[choice-1]

	// A series is added one season at a time, so a whole run does not pull every season at
	// once. season < 0 means all. Movies have no season.
	season := -1
	if c.tv {
		var ok bool
		if season, ok = c.chooseSeason(a, it, o); !ok {
			fmt.Fprintln(a.Stdout, "Nothing added.")
			return 1
		}
	}

	// Already in the library: search again instead of adding twice.
	if it.ID > 0 {
		if !c.tv && it.HasFile {
			fmt.Fprintf(a.Stdout, "%s is already in the library.\n", it.label())
			return 0
		}
		// The quality policy holds only for items on its profile. One added before it (on
		// Any, which takes disc images, 720p and SD) is moved to it before the search.
		if err := c.useProfile(a, it, o.quality); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			return 1
		}
		if c.tv && season > 0 && o.episode > 0 {
			if err := c.searchEpisode(it.ID, season, o.episode); err != nil {
				fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
				return 1
			}
			fmt.Fprintf(a.Stdout, "%s is already added: %s searches S%02dE%02d again. Follow it with: anvil media status\n", it.label(), c.name(), season, o.episode)
			return 0
		}
		if c.tv && season > 0 {
			if err := c.searchSeason(it.ID, season); err != nil {
				fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
				return 1
			}
			fmt.Fprintf(a.Stdout, "%s is already added: %s searches season %d again.\n", it.label(), c.name(), season)
			if !c.widerSeason(a, o.prowlarr, it.Title, it.ID, season) {
				return 1
			}
			return 0
		}
		cmd := map[string]any{"name": "MoviesSearch", "movieIds": []int{it.ID}}
		if c.tv {
			cmd = map[string]any{"name": "SeriesSearch", "seriesId": it.ID}
		}
		if err := c.do("POST", "command", cmd, nil); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			return 1
		}
		if !c.tv {
			fmt.Fprintf(a.Stdout, "%s is already added: %s searches for it again.\n", it.label(), c.name())
			if !c.widerMovie(a, o.prowlarr, it.Title, it.Year, it.ID) {
				return 1
			}
			return 0
		}
		fmt.Fprintf(a.Stdout, "%s is already added: %s searches for it again. Follow it with: anvil media status\n", it.label(), c.name())
		return 0
	}

	profileID, profileName, err := c.profile(o.quality)
	if err != nil {
		fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
		return 1
	}
	root, free, err := c.rootFolder()
	if err != nil {
		fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
		return 1
	}
	if free < mediaLowSpace && !o.yes {
		fmt.Fprintf(a.Stdout, "Only %s free in %s.\n", human(free), root)
		if !app.AskYesNo(a.Stdin, a.Stdout, "Add it anyway?") {
			fmt.Fprintln(a.Stdout, "Nothing added.")
			return 1
		}
	}

	body := it.Raw
	body["qualityProfileId"] = profileID
	body["rootFolderPath"] = root
	body["monitored"] = true
	if c.tv {
		body["seasonFolder"] = true
		if season > 0 {
			// Monitor only the chosen season; its episodes are searched after the add.
			body["seasons"] = seasonsMonitoring(it, season)
			body["addOptions"] = map[string]any{"monitor": "none", "searchForMissingEpisodes": false}
		} else {
			body["addOptions"] = map[string]any{"monitor": "all", "searchForMissingEpisodes": true}
		}
	} else {
		body["minimumAvailability"] = "released"
		body["addOptions"] = map[string]any{"searchForMovie": true}
	}
	var created struct {
		ID int `json:"id"`
	}
	if err := c.do("POST", c.kind(), body, &created); err != nil {
		fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
		return 1
	}
	what := it.label()
	switch {
	case c.tv && season > 0 && o.episode > 0:
		what = fmt.Sprintf("%s S%02dE%02d", it.label(), season, o.episode)
		if err := c.searchEpisode(created.ID, season, o.episode); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: added, but the episode search failed: %v\n", err)
			return 1
		}
	case c.tv && season > 0:
		what = fmt.Sprintf("%s season %d", it.label(), season)
		if err := c.searchSeason(created.ID, season); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: added, but the season search failed: %v\n", err)
			return 1
		}
	}
	fmt.Fprintf(a.Stdout, "Added %s (%s, %s free). %s is searching for it now.\n", what, profileName, human(free), c.name())
	if c.tv && season > 0 {
		// A single episode leans on Sonarr's own search; the wider Prowlarr pass is season-level.
		if o.episode == 0 && !c.widerSeason(a, o.prowlarr, it.Title, created.ID, season) {
			return 1
		}
		fmt.Fprintln(a.Stdout, "Follow it with: anvil media status")
		return 0
	}
	if !c.tv {
		if !c.widerMovie(a, o.prowlarr, it.Title, it.Year, created.ID) {
			return 1
		}
		return 0
	}
	fmt.Fprintln(a.Stdout, "Follow it with: anvil media status")
	return 0
}

// seasonNumbers lists the real seasons (not specials, season 0) a lookup result has, sorted.
func seasonNumbers(it item) []int {
	var ns []int
	for _, s := range it.Seasons {
		if m, ok := s.(map[string]any); ok {
			if n, ok := m["seasonNumber"].(float64); ok && int(n) > 0 {
				ns = append(ns, int(n))
			}
		}
	}
	sort.Ints(ns)
	return ns
}

// seasonsMonitoring returns the lookup's seasons with only the chosen one monitored.
func seasonsMonitoring(it item, season int) []map[string]any {
	out := []map[string]any{}
	for _, s := range it.Seasons {
		if m, ok := s.(map[string]any); ok {
			n, _ := m["seasonNumber"].(float64)
			out = append(out, map[string]any{"seasonNumber": int(n), "monitored": int(n) == season})
		}
	}
	return out
}

// chooseSeason asks which season of a series to get. It returns -1 for all seasons, or the
// chosen season number; ok is false when the answer is not a listed season (the caller then
// adds nothing). --season N skips the question; --yes with no season means all.
func (c arr) chooseSeason(a *app.App, it item, o mediaOpts) (int, bool) {
	ns := seasonNumbers(it)
	if len(ns) == 0 {
		return -1, true // nothing listed (a brand-new series): fall back to all
	}
	if o.season != 0 {
		for _, n := range ns {
			if n == o.season {
				return o.season, true
			}
		}
		fmt.Fprintf(a.Stderr, "anvil: media: %s has no season %d (it has %v)\n", it.label(), o.season, ns)
		return 0, false
	}
	if o.yes {
		return -1, true // non-interactive: every season
	}
	fmt.Fprintf(a.Stdout, "Which season of %s? [%d-%d, or 'all'] ", it.label(), ns[0], ns[len(ns)-1])
	ans, ok := app.ReadLine(a.Stdin)
	ans = strings.TrimSpace(strings.ToLower(ans))
	switch {
	case !ok:
		return 0, false
	case ans == "all" || ans == "a":
		return -1, true
	}
	n, err := strconv.Atoi(ans)
	if err != nil {
		return 0, false
	}
	for _, s := range ns {
		if s == n {
			return n, true
		}
	}
	fmt.Fprintf(a.Stderr, "anvil: media: no season %d (it has %v)\n", n, ns)
	return 0, false
}

// How long searchSeason waits for Sonarr to load a new series' episodes, and how often it
// checks. Tests set these to near zero.
var (
	episodeWait = 90 * time.Second
	episodePoll = 3 * time.Second
)

// searchSeason monitors a season's episodes and searches the indexers for them. Sonarr loads
// a new series' episodes from its metadata source a few seconds after the add, so this waits
// for the season's episodes to appear before monitoring and searching them.
func (c arr) searchSeason(seriesID, season int) error {
	var ids []int
	deadline := time.Now().Add(episodeWait)
	for {
		var eps []struct {
			ID     int `json:"id"`
			Season int `json:"seasonNumber"`
		}
		if err := c.do("GET", fmt.Sprintf("episode?seriesId=%d", seriesID), nil, &eps); err != nil {
			return err
		}
		ids = ids[:0]
		for _, e := range eps {
			if e.Season == season {
				ids = append(ids, e.ID)
			}
		}
		if len(ids) > 0 {
			break
		}
		if time.Now().After(deadline) {
			if len(eps) > 0 {
				return fmt.Errorf("season %d has no episodes (does the series have it?)", season)
			}
			return fmt.Errorf("Sonarr has not loaded the episodes yet; run the same command again in a minute")
		}
		time.Sleep(episodePoll)
	}
	if err := c.do("PUT", "episode/monitor", map[string]any{"episodeIds": ids, "monitored": true}, nil); err != nil {
		return err
	}
	// Monitor the series and this season too, not only the episodes. On a series already in the
	// library, searching without this grabs only what one search happens to find and never
	// pursues the rest, because Sonarr does not keep searching an unmonitored season.
	if err := c.monitorSeason(seriesID, season); err != nil {
		return err
	}
	return c.do("POST", "command", map[string]any{"name": "SeasonSearch", "seriesId": seriesID, "seasonNumber": season}, nil)
}

// monitorSeason turns monitoring on for the series and the given season, leaving the other
// seasons as they are. Sonarr needs both on to keep searching a season's missing episodes.
func (c arr) monitorSeason(seriesID, season int) error {
	var sr map[string]any
	if err := c.do("GET", fmt.Sprintf("series/%d", seriesID), nil, &sr); err != nil {
		return err
	}
	sr["monitored"] = true
	if seasons, ok := sr["seasons"].([]any); ok {
		for _, se := range seasons {
			if m, ok := se.(map[string]any); ok {
				if n, ok := m["seasonNumber"].(float64); ok && int(n) == season {
					m["monitored"] = true
				}
			}
		}
	}
	return c.do("PUT", fmt.Sprintf("series/%d", seriesID), sr, nil)
}

// searchEpisode monitors one episode of a season and searches the indexers for just it. Like
// searchSeason it waits for Sonarr to load the series' episodes after an add, then narrows to the
// one with this episode number.
func (c arr) searchEpisode(seriesID, season, episode int) error {
	var epID int
	deadline := time.Now().Add(episodeWait)
	for {
		var eps []struct {
			ID      int `json:"id"`
			Season  int `json:"seasonNumber"`
			Episode int `json:"episodeNumber"`
		}
		if err := c.do("GET", fmt.Sprintf("episode?seriesId=%d", seriesID), nil, &eps); err != nil {
			return err
		}
		epID = 0
		loaded := false
		for _, e := range eps {
			if e.Season == season {
				loaded = true
				if e.Episode == episode {
					epID = e.ID
				}
			}
		}
		if epID > 0 {
			break
		}
		if time.Now().After(deadline) {
			if loaded {
				return fmt.Errorf("season %d has no episode %d", season, episode)
			}
			if len(eps) > 0 {
				return fmt.Errorf("season %d has no episodes (does the series have it?)", season)
			}
			return fmt.Errorf("Sonarr has not loaded the episodes yet; run the same command again in a minute")
		}
		time.Sleep(episodePoll)
	}
	if err := c.do("PUT", "episode/monitor", map[string]any{"episodeIds": []int{epID}, "monitored": true}, nil); err != nil {
		return err
	}
	// The series and its season must be monitored too, or Sonarr will not pursue the episode.
	if err := c.monitorSeason(seriesID, season); err != nil {
		return err
	}
	return c.do("POST", "command", map[string]any{"name": "EpisodeSearch", "episodeIds": []int{epID}}, nil)
}

// useProfile puts an item that is in the library on the profile get would add it with,
// when it is on another one, and says so.
func (c arr) useProfile(a *app.App, it item, want string) error {
	id, name, err := c.profile(want)
	if err != nil {
		return err
	}
	var cur map[string]any
	if err := c.do("GET", fmt.Sprintf("%s/%d", c.kind(), it.ID), nil, &cur); err != nil {
		return err
	}
	old, _ := cur["qualityProfileId"].(float64)
	if int(old) == id {
		return nil
	}
	oldName := fmt.Sprintf("profile %d", int(old))
	var ps []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if c.do("GET", "qualityprofile", nil, &ps) == nil {
		for _, p := range ps {
			if p.ID == int(old) {
				oldName = p.Name
			}
		}
	}
	cur["qualityProfileId"] = id
	if err := c.do("PUT", fmt.Sprintf("%s/%d", c.kind(), it.ID), cur, nil); err != nil {
		return err
	}
	fmt.Fprintf(a.Stdout, "Moved %s to the %s profile (it was on %s).\n", it.label(), name, oldName)
	return nil
}

func (c arr) profile(want string) (int, string, error) {
	var ps []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if err := c.do("GET", "qualityprofile", nil, &ps); err != nil {
		return 0, "", err
	}
	if len(ps) == 0 {
		return 0, "", fmt.Errorf("%s has no quality profile", c.name())
	}
	names := []string{want}
	if want == "" {
		// 1080p+ is the policy profile (role arr_stack, tag arr_quality). HD-1080p is the
		// apps' own default, for a setup where the role has not run yet.
		names = []string{"1080p+", "HD-1080p"}
	}
	for _, name := range names {
		for _, p := range ps {
			if strings.EqualFold(p.Name, name) {
				return p.ID, p.Name, nil
			}
		}
	}
	if want != "" {
		have := make([]string, len(ps))
		for i, p := range ps {
			have[i] = p.Name
		}
		return 0, "", fmt.Errorf("%s has no quality profile %q (it has: %s)", c.name(), want, strings.Join(have, ", "))
	}
	return ps[0].ID, ps[0].Name, nil
}

func (c arr) rootFolder() (string, int64, error) {
	var rs []struct {
		Path      string `json:"path"`
		FreeSpace int64  `json:"freeSpace"`
	}
	if err := c.do("GET", "rootfolder", nil, &rs); err != nil {
		return "", 0, err
	}
	if len(rs) == 0 {
		return "", 0, fmt.Errorf("%s has no root folder", c.name())
	}
	return rs[0].Path, rs[0].FreeSpace, nil
}

func human(b int64) string {
	const g = 1 << 30
	if b >= g {
		return fmt.Sprintf("%.1f GB", float64(b)/g)
	}
	return fmt.Sprintf("%d MB", b>>20)
}

// queueRecord is one download in Radarr's or Sonarr's queue.
type queueRecord struct {
	ID         int     `json:"id"`
	DownloadID string  `json:"downloadId"`
	MovieID    int     `json:"movieId"`
	SeriesID   int     `json:"seriesId"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	State      string  `json:"trackedDownloadState"`
	Health     string  `json:"trackedDownloadStatus"`
	Size       float64 `json:"size"`
	SizeLeft   float64 `json:"sizeleft"`
	TimeLeft   string  `json:"timeleft"`
	Error      string  `json:"errorMessage"`
	Messages   []struct {
		Messages []string `json:"messages"`
	} `json:"statusMessages"`
	Movie *struct {
		Title string `json:"title"`
		Year  int    `json:"year"`
	} `json:"movie"`
	Series *struct {
		Title string `json:"title"`
	} `json:"series"`
	Episode *struct {
		Season  int `json:"seasonNumber"`
		Episode int `json:"episodeNumber"`
	} `json:"episode"`
}

func (q queueRecord) label() string {
	switch {
	case q.Movie != nil && q.Movie.Year > 0:
		return fmt.Sprintf("%s (%d)", q.Movie.Title, q.Movie.Year)
	case q.Movie != nil:
		return q.Movie.Title
	case q.Series != nil && q.Episode != nil:
		return fmt.Sprintf("%s S%02dE%02d", q.Series.Title, q.Episode.Season, q.Episode.Episode)
	case q.Series != nil:
		return q.Series.Title
	}
	return q.Title
}

func (q queueRecord) progress() string {
	if q.Size <= 0 {
		return "  -"
	}
	return fmt.Sprintf("%3.0f%%", 100*(q.Size-q.SizeLeft)/q.Size)
}

// note is the first thing worth telling: an error, a warning, or why it waits.
func (q queueRecord) note() string {
	if q.Error != "" {
		return q.Error
	}
	for _, m := range q.Messages {
		for _, s := range m.Messages {
			if s != "" {
				return s
			}
		}
	}
	return ""
}

func (c arr) queue() ([]queueRecord, error) {
	extra := "includeMovie=true"
	if c.tv {
		extra = "includeSeries=true&includeEpisode=true"
	}
	var page struct {
		Records []queueRecord `json:"records"`
	}
	if err := c.do("GET", "queue?pageSize=200&"+extra, nil, &page); err != nil {
		return nil, err
	}
	return page.Records, nil
}

// wanted lists what is monitored, has no file and is not downloading: still searched for.
func (c arr) wanted() ([]string, error) {
	extra := ""
	if c.tv {
		extra = "&includeSeries=true"
	}
	var page struct {
		Total   int `json:"totalRecords"`
		Records []struct {
			Title  string `json:"title"`
			Year   int    `json:"year"`
			Series *struct {
				Title string `json:"title"`
			} `json:"series"`
		} `json:"records"`
	}
	if err := c.do("GET", "wanted/missing?pageSize=200&monitored=true"+extra, nil, &page); err != nil {
		return nil, err
	}
	if !c.tv {
		out := make([]string, 0, len(page.Records))
		for _, r := range page.Records {
			out = append(out, item{Title: r.Title, Year: r.Year}.label())
		}
		return out, nil
	}
	// Episodes: one line per series with its count.
	count := map[string]int{}
	for _, r := range page.Records {
		if r.Series != nil {
			count[r.Series.Title]++
		}
	}
	out := make([]string, 0, len(count))
	for t, n := range count {
		out = append(out, fmt.Sprintf("%s (%d episodes)", t, n))
	}
	sort.Strings(out)
	return out, nil
}

func mediaStatus(a *app.App, radarr, sonarr arr, watch bool) int {
	for {
		code := mediaStatusOnce(a, radarr, sonarr)
		if !watch || code != 0 {
			return code
		}
		time.Sleep(10 * time.Second)
		if a.TTY {
			fmt.Fprint(a.Stdout, "\033[H\033[2J")
		} else {
			fmt.Fprintln(a.Stdout)
		}
	}
}

func mediaStatusOnce(a *app.App, radarr, sonarr arr) int {
	failed := false
	var downloads []queueRecord
	var wanted []string
	for _, c := range []arr{radarr, sonarr} {
		q, err := c.queue()
		if err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			failed = true
			continue
		}
		downloads = append(downloads, q...)
		w, err := c.wanted()
		if err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			failed = true
			continue
		}
		inQueue := map[string]bool{}
		for _, d := range q {
			inQueue[d.label()] = true
		}
		for _, x := range w {
			if !inQueue[x] {
				wanted = append(wanted, x)
			}
		}
	}

	fmt.Fprintln(a.Stdout, "Downloading")
	if len(downloads) == 0 {
		fmt.Fprintln(a.Stdout, "  nothing")
	}
	for _, d := range downloads {
		eta := d.TimeLeft
		if eta == "" {
			eta = "-"
		}
		state := d.State
		if state == "" {
			state = d.Status
		}
		fmt.Fprintf(a.Stdout, "  %s  %-45s %9s  eta %-9s %s\n", d.progress(), oneLine(d.label(), 45), human(int64(d.Size)), eta, state)
		if n := d.note(); n != "" && d.Health != "ok" {
			fmt.Fprintf(a.Stdout, "        %s\n", oneLine(n, 100))
		}
	}
	fmt.Fprintln(a.Stdout, "Searching (added, nothing found or grabbed yet)")
	if len(wanted) == 0 {
		fmt.Fprintln(a.Stdout, "  nothing")
	}
	for _, w := range wanted {
		fmt.Fprintf(a.Stdout, "  %s\n", w)
	}
	for _, c := range []arr{radarr, sonarr} {
		if root, free, err := c.rootFolder(); err == nil {
			fmt.Fprintf(a.Stdout, "Free space for %s: %s (%s)\n", map[bool]string{false: "movies", true: "series"}[c.tv], human(free), root)
		}
	}
	if failed {
		return 1
	}
	return 0
}

// stuck is a download Radarr or Sonarr has flagged: stalled, failed, or import-blocked
// (trackedDownloadStatus warning or error). Healthy downloads are "ok" and are left alone.
func (q queueRecord) stuck() bool {
	return q.Health == "warning" || q.Health == "error"
}

// statusWord is the short state shown next to a stuck download.
func (q queueRecord) statusWord() string {
	if q.State != "" {
		return q.State
	}
	return q.Status
}

// removeQueue deletes one queue item, removing it from qBittorrent and blocklisting the
// release so the same bad torrent is not grabbed again. A 404 means a season pack's sibling
// episode already took the whole torrent with an earlier delete, which is fine.
func (c arr) removeQueue(id int) error {
	err := c.do("DELETE", fmt.Sprintf("queue/%d?removeFromClient=true&blocklist=true", id), nil, nil)
	if err != nil && strings.Contains(err.Error(), "returned 404") {
		return nil
	}
	return err
}

// mediaUnstick clears the stalled, failed or import-blocked downloads from both Radarr and
// Sonarr, blocklists those releases, and searches again for a better one.
func mediaUnstick(a *app.App, radarr, sonarr arr, o mediaOpts) int {
	type victim struct {
		c   arr
		rec queueRecord
	}
	var victims []victim
	failed := false
	for _, c := range []arr{radarr, sonarr} {
		q, err := c.queue()
		if err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			failed = true
			continue
		}
		for _, r := range q {
			if r.stuck() {
				victims = append(victims, victim{c, r})
			}
		}
	}
	if len(victims) == 0 {
		fmt.Fprintln(a.Stdout, "Nothing stuck: every download is healthy.")
		if failed {
			return 1
		}
		return 0
	}
	fmt.Fprintln(a.Stdout, "Stuck downloads (stalled, failed, or import-blocked):")
	for _, v := range victims {
		line := fmt.Sprintf("  %-45s [%s]", oneLine(v.rec.label(), 45), v.rec.statusWord())
		if n := v.rec.note(); n != "" {
			line += " - " + oneLine(n, 70)
		}
		fmt.Fprintln(a.Stdout, line)
	}
	if !o.yes && !app.AskYesNo(a.Stdin, a.Stdout, "Remove these, blocklist the releases, and search again?") {
		fmt.Fprintln(a.Stdout, "Nothing changed.")
		return 1
	}
	seen := map[string]bool{} // a season pack is one torrent across many episodes: delete it once
	searchMovies := map[int]bool{}
	searchSeries := map[int]bool{}
	removed := 0
	for _, v := range victims {
		if v.rec.MovieID > 0 {
			searchMovies[v.rec.MovieID] = true
		}
		if v.rec.SeriesID > 0 {
			searchSeries[v.rec.SeriesID] = true
		}
		if v.rec.DownloadID != "" {
			if seen[v.rec.DownloadID] {
				continue
			}
			seen[v.rec.DownloadID] = true
		}
		if err := v.c.removeQueue(v.rec.ID); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			failed = true
			continue
		}
		removed++
	}
	for id := range searchMovies {
		if err := radarr.do("POST", "command", map[string]any{"name": "MoviesSearch", "movieIds": []int{id}}, nil); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			failed = true
		}
	}
	for id := range searchSeries {
		if err := sonarr.do("POST", "command", map[string]any{"name": "SeriesSearch", "seriesId": id}, nil); err != nil {
			fmt.Fprintf(a.Stderr, "anvil: media: %v\n", err)
			failed = true
		}
	}
	fmt.Fprintf(a.Stdout, "Removed and blocklisted %d download(s); re-searching %d item(s). Follow with: anvil media status\n",
		removed, len(searchMovies)+len(searchSeries))
	if failed {
		return 1
	}
	return 0
}
