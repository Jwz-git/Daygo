package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Jwz-git/Daygo/internal/app/apperr"
	"github.com/Jwz-git/Daygo/internal/domain"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/storage"
	"github.com/Jwz-git/Daygo/internal/timeutil"
)

const (
	statusPanelMaxPlans = 3
	statusPanelTimeout  = 2 * time.Second
)

var errStatusPanelPlanChanged = errors.New("status panel plan changed")

type statusPanelSession struct {
	id     uint64
	ctx    context.Context
	cancel context.CancelFunc
}

func (b *Backend) statusPanelSnapshot(ctx context.Context) platform.StatusPanelSnapshot {
	now := b.clock.Now()
	loc := now.Location()
	day := timeutil.LogicalDay(now, loc)
	labels := b.statusLabels.get()
	writable, _ := b.instanceOwnership()

	dateText := day
	if len(day) == 10 {
		dateText = day[5:7] + "/" + day[8:10]
	}

	snap := platform.StatusPanelSnapshot{
		LogicalDay:           day,
		DayBadge:             strings.ReplaceAll(labels.PanelToday, "{date}", dateText),
		Pause15Short:         labels.PanelPause15,
		Pause30Short:         labels.PanelPause30,
		Pause60Short:         labels.PanelPause60,
		PauseIndefiniteShort: labels.PanelPauseIndefinite,
		QuitShort:            labels.PanelQuitShort,
		PlanSectionTitle:     labels.PanelPlanTitle,
		Plans:                []platform.StatusPanelPlanItem{},
		CanTogglePlans:       writable,
	}

	store := b.store()
	if store == nil {
		return snap
	}
	dayStart, dayEnd, err := timeutil.DayWindow(day, loc)
	if err != nil {
		return snap
	}

	minutes, minutesErr := store.Cards().CategoryMinutesInRange(ctx, dayStart, dayEnd)
	categories, catErr := store.Categories().List(ctx)
	goal, refs, goalFound, goalErr := store.Goals().Get(ctx, day)
	if minutesErr == nil && catErr == nil && goalErr == nil {
		populateStatusPanelSummary(&snap, minutes, categories, goal, refs, goalFound, labels)
	}

	blocks, planErr := store.Plans().ForDay(ctx, day)
	if planErr == nil && len(blocks) > 0 {
		populateStatusPanelPlans(&snap, blocks, now.Unix(), dayEnd, loc, labels)
	}
	return snap
}

func populateStatusPanelSummary(
	snap *platform.StatusPanelSnapshot,
	minutes []storage.CategoryMinutes,
	categories []domain.Category,
	goal storage.DayGoal,
	refs []storage.GoalCategoryRef,
	goalFound bool,
	labels StatusItemLabelsDTO,
) {
	snap.ShowSummary = true
	systemNames := map[string]bool{"system": true}
	idleNames := map[string]bool{}
	catNameByID := map[string]string{}
	for _, cat := range categories {
		norm := normalizeCategoryName(cat.Name)
		catNameByID[cat.ID] = norm
		if cat.IsSystem {
			systemNames[norm] = true
		}
		if cat.IsIdle {
			idleNames[norm] = true
		}
	}

	minutesByName := map[string]float64{}
	var trackedMinutes float64
	for _, entry := range minutes {
		norm := normalizeCategoryName(entry.Name)
		if systemNames[norm] {
			continue
		}
		minutesByName[norm] += entry.Minutes
		if !entry.IsIdle && !idleNames[norm] {
			trackedMinutes += entry.Minutes
		}
	}

	hasGoal := goalFound && !goal.IsSkipped && (goal.FocusTargetMinutes > 0 || goal.DistractionLimitMinutes > 0)
	if !hasGoal {
		snap.FocusCaption = labels.PanelTracked
		snap.FocusValue = formatPanelDuration(trackedMinutes, labels)
		return
	}

	snap.FocusCaption = labels.PanelFocus
	// Match the timeline goal: only its selected categories count. Plan
	// reminders separately measure embedded distraction and the built-in category.
	var focusMinutes, distractionMinutes float64
	for _, ref := range refs {
		name, ok := catNameByID[ref.CategoryID]
		if !ok {
			name = normalizeCategoryName(ref.Name)
		}
		switch ref.Role {
		case storage.GoalRoleFocus:
			focusMinutes += minutesByName[name]
		case storage.GoalRoleDistraction:
			distractionMinutes += minutesByName[name]
		}
	}

	if goal.FocusTargetMinutes > 0 {
		target := float64(goal.FocusTargetMinutes)
		snap.FocusValue = formatPanelDuration(focusMinutes, labels) + " / " + formatPanelDuration(target, labels)
		snap.ShowProgressBar = true
		snap.FocusProgress = clampUnit(focusMinutes / target)
		snap.FocusFulfilled = focusMinutes >= target
	} else {
		snap.FocusValue = formatPanelDuration(focusMinutes, labels)
	}

	snap.ShowDistraction = true
	snap.DistractionCaption = labels.PanelDistraction
	snap.DistractionValue = formatPanelDuration(distractionMinutes, labels)
	snap.DistractionOver = goal.DistractionLimitMinutes > 0 && distractionMinutes > float64(goal.DistractionLimitMinutes)
}

func populateStatusPanelPlans(
	snap *platform.StatusPanelSnapshot,
	blocks []storage.PlanBlock,
	nowTs int64,
	dayEnd time.Time,
	loc *time.Location,
	labels StatusItemLabelsDTO,
) {
	doneCount := 0
	type rankedBlock struct {
		block storage.PlanBlock
		rank  int
	}
	ranked := make([]rankedBlock, 0, len(blocks))
	for _, block := range blocks {
		if block.Status == storage.PlanStatusDone {
			doneCount++
		}
		ranked = append(ranked, rankedBlock{block: block, rank: planPanelRank(block, nowTs)})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank < ranked[j].rank
		}
		// Active and upcoming sort by ascending start time.
		if ranked[i].rank <= 1 {
			if ranked[i].block.StartTs != ranked[j].block.StartTs {
				return ranked[i].block.StartTs < ranked[j].block.StartTs
			}
			if ranked[i].block.EndTs != ranked[j].block.EndTs {
				return ranked[i].block.EndTs < ranked[j].block.EndTs
			}
			return ranked[i].block.ID < ranked[j].block.ID
		}
		left, right := planPanelRecency(ranked[i].block), planPanelRecency(ranked[j].block)
		if left != right {
			return left > right
		}
		if ranked[i].block.StartTs != ranked[j].block.StartTs {
			return ranked[i].block.StartTs > ranked[j].block.StartTs
		}
		return ranked[i].block.ID < ranked[j].block.ID
	})

	snap.PlanCountText = fmt.Sprintf("%d / %d", doneCount, len(blocks))
	limit := min(len(ranked), statusPanelMaxPlans)
	snap.Plans = make([]platform.StatusPanelPlanItem, 0, limit)
	for _, entry := range ranked[:limit] {
		block := entry.block
		active := entry.rank == 0
		badge := ""
		if active {
			badge = labels.PanelPlanActive
		}
		snap.Plans = append(snap.Plans, platform.StatusPanelPlanItem{
			ID:        block.ID,
			TimeRange: planClock(block.StartTs, dayEnd, loc) + "–" + planClock(block.EndTs, dayEnd, loc),
			Title:     block.Title,
			Status:    block.Status,
			Active:    active,
			Badge:     badge,
		})
	}
	if len(blocks) > limit {
		snap.MorePlansText = strings.ReplaceAll(labels.PanelMorePlans, "{count}", strconv.Itoa(len(blocks)-limit))
	}
}

func planPanelRank(block storage.PlanBlock, nowTs int64) int {
	switch block.Status {
	case storage.PlanStatusDone:
		return 3
	case storage.PlanStatusSkipped:
		return 4
	default:
		if block.StartTs <= nowTs && nowTs < block.EndTs {
			return 0
		}
		if nowTs < block.StartTs {
			return 1
		}
		return 2
	}
}

func planPanelRecency(block storage.PlanBlock) int64 {
	if block.Status == storage.PlanStatusDone && block.CompletedAt != nil {
		return block.CompletedAt.Unix()
	}
	return block.StartTs
}

func normalizeCategoryName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func clampUnit(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func formatPanelDuration(minutes float64, labels StatusItemLabelsDTO) string {
	if math.IsNaN(minutes) || minutes < 0 {
		minutes = 0
	}
	total := int(math.Round(minutes))
	hours, remainder := total/60, total%60
	switch {
	case hours == 0:
		return strings.ReplaceAll(labels.PanelDurationMinutes, "{count}", strconv.Itoa(remainder))
	case remainder == 0:
		return strings.ReplaceAll(labels.PanelDurationHours, "{count}", strconv.Itoa(hours))
	default:
		return strings.NewReplacer("{hours}", strconv.Itoa(hours), "{minutes}", strconv.Itoa(remainder)).Replace(labels.PanelDurationHoursMinutes)
	}
}

// The UI thread changes session ownership and cancels it without waiting for
// the worker that reads the database. The native view also checks the session
// when it applies a payload asynchronously.
func (b *Backend) openStatusPanel(ctx context.Context, id uint64) *statusPanelSession {
	ctx, cancel := context.WithCancel(ctx)
	session := &statusPanelSession{id: id, ctx: ctx, cancel: cancel}
	if previous := b.statusPanelSession.Swap(session); previous != nil {
		previous.cancel()
	}
	return session
}

func (b *Backend) closeStatusPanel(id uint64) {
	session := b.statusPanelSession.Load()
	if session != nil && session.id == id && b.statusPanelSession.CompareAndSwap(session, nil) {
		session.cancel()
	}
}

func (b *Backend) pushStatusPanel(session *statusPanelSession) error {
	b.statusPanelMu.Lock()
	defer b.statusPanelMu.Unlock()
	return b.pushStatusPanelLocked(session)
}

func (b *Backend) pushStatusPanelLocked(session *statusPanelSession) error {
	if err := session.ctx.Err(); err != nil {
		return err
	}
	host, ok := b.system.(platform.StatusPanelHost)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(session.ctx, statusPanelTimeout)
	defer cancel()
	snapshot := b.statusPanelSnapshot(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	return host.SetStatusPanel(ctx, session.id, snapshot)
}

func (b *Backend) refreshVisibleStatusPanel() {
	if session := b.statusPanelSession.Load(); session != nil {
		_ = b.pushStatusPanel(session)
	}
}

func (b *Backend) toggleStatusPanelPlan(session *statusPanelSession, day string, blockID int64, previous string) error {
	b.statusPanelMu.Lock()
	defer b.statusPanelMu.Unlock()
	if err := session.ctx.Err(); err != nil {
		return err
	}
	if err := b.requireTimelineWrite(); err != nil {
		return err
	}
	now := b.clock.Now()
	if day != timeutil.LogicalDay(now, now.Location()) || !storage.ValidPlanStatus(previous) {
		_ = b.pushStatusPanelLocked(session)
		return errStatusPanelPlanChanged
	}

	status := storage.PlanStatusDone
	if previous == storage.PlanStatusDone {
		status = storage.PlanStatusPlanned
	}
	ctx, cancel := context.WithTimeout(session.ctx, timelineTimeout)
	defer cancel()
	store := b.store()
	if store == nil {
		return apperr.E(apperr.DatabaseError, "plans require a database", nil)
	}
	if err := store.Plans().SetStatusIfCurrent(ctx, blockID, day, previous, status); err != nil {
		if storage.IsKind(err, storage.KindNotFound) {
			_ = b.pushStatusPanelLocked(session)
			return errStatusPanelPlanChanged
		}
		return mapStorageError("set status panel plan status", err)
	}
	b.planChanged(day)
	if err := b.pushStatusPanelLocked(session); err != nil && session.ctx.Err() == nil {
		log.Printf("status panel refresh after plan update unavailable: %v", err)
	}
	return nil
}

func (b *Backend) requestStatusPanelPlans(id uint64) bool {
	session := b.statusPanelSession.Load()
	if session == nil || session.id != id || session.ctx.Err() != nil {
		return false
	}
	now := b.clock.Now()
	day := timeutil.LogicalDay(now, now.Location())
	b.statusPanelPlanDay.Store(&day)
	return true
}

// TakeStatusPanelPlanDay gives both a live WebView and a newly mounted one
// the pending navigation once, even when the wake-up event arrived early.
func (b *Backend) TakeStatusPanelPlanDay() string {
	if day := b.statusPanelPlanDay.Swap(nil); day != nil {
		return *day
	}
	return ""
}
