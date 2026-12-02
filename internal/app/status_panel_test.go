package app

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/app/apperr"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
	"github.com/Jwz-git/Daygo/internal/storage"
)

func categoryIDByName(t *testing.T, b *Backend, name string) string {
	t.Helper()
	cats, err := b.store().Categories().List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, cat := range cats {
		if cat.Name == name {
			return cat.ID
		}
	}
	t.Fatalf("category %q not found", name)
	return ""
}

func TestStatusPanelRespectsFourAMLogicalDayAndClipsCards(t *testing.T) {
	system := fake.NewSystem()
	store := openTestStore(t, t.TempDir(), false)
	// 02:30 on Dec 2 still belongs to logical day 2026-12-01.
	now := localAt(2026, 12, 2, 2, 30)
	b := newBackend(fixedClock{now: now}, system, store, true, true)
	seedPlanCategory(t, b, "cat-work", "Work")
	workID := categoryIDByName(t, b, "Work")
	distractID := categoryIDByName(t, b, "Distraction")

	// Card starting at 03:30 on Dec 1 and ending at 05:00 on Dec 1: only 60m
	// (04:00–05:00) falls inside logical day 2026-12-01.
	seedCard(t, b, "Work", localAt(2026, 12, 1, 3, 30), localAt(2026, 12, 1, 5, 0))
	// 2h 15m of additional Work inside 2026-12-01 -> total focus = 3h 15m (195m).
	seedCard(t, b, "Work", localAt(2026, 12, 1, 10, 0), localAt(2026, 12, 1, 12, 15))
	// 18m of Distraction.
	seedCard(t, b, "Distraction", localAt(2026, 12, 1, 13, 0), localAt(2026, 12, 1, 13, 18))
	// System cards must never count toward focus or tracked totals.
	seedCard(t, b, "System", localAt(2026, 12, 1, 14, 0), localAt(2026, 12, 1, 15, 0))

	if err := b.SaveDayGoal(DayGoalDTO{
		Day:                     "2026-12-01",
		FocusTargetMinutes:      240,
		DistractionLimitMinutes: 30,
		FocusCategories:         []GoalCategoryRefDTO{{CategoryID: workID, Name: "Work"}},
		DistractionCategories:   []GoalCategoryRefDTO{{CategoryID: distractID, Name: "Distraction"}},
	}); err != nil {
		t.Fatal(err)
	}

	snap := b.statusPanelSnapshot(context.Background())
	if snap.DayBadge != "今日 12/01" {
		t.Fatalf("dayBadge = %q, want 今日 12/01", snap.DayBadge)
	}
	if !snap.ShowSummary || !snap.ShowProgressBar || !snap.ShowDistraction {
		t.Fatalf("summary flags unexpected: %+v", snap)
	}
	if snap.FocusValue != "3 小时 15 分钟 / 4 小时" {
		t.Fatalf("focusValue = %q, want 3 小时 15 分钟 / 4 小时", snap.FocusValue)
	}
	wantProgress := 195.0 / 240.0
	if math.Abs(snap.FocusProgress-wantProgress) > 0.001 || snap.FocusFulfilled {
		t.Fatalf("focusProgress=%v fulfilled=%v want=%v", snap.FocusProgress, snap.FocusFulfilled, wantProgress)
	}
	if snap.DistractionValue != "18 分钟" || snap.DistractionOver {
		t.Fatalf("distraction=%q over=%v", snap.DistractionValue, snap.DistractionOver)
	}
	if len(snap.Plans) != 0 || snap.PlanCountText != "" {
		t.Fatalf("expected hidden plan section when no plans, got count=%q plans=%+v", snap.PlanCountText, snap.Plans)
	}
}

func TestStatusPanelWithoutGoalShowsTrackedDurationOnly(t *testing.T) {
	system := fake.NewSystem()
	store := openTestStore(t, t.TempDir(), false)
	b := newBackend(fixedClock{now: localAt(2026, 12, 2, 15, 0)}, system, store, true, true)
	seedPlanCategory(t, b, "cat-work", "Work")
	seedCard(t, b, "Work", localAt(2026, 12, 2, 9, 0), localAt(2026, 12, 2, 11, 30))
	seedCard(t, b, "Idle", localAt(2026, 12, 2, 11, 30), localAt(2026, 12, 2, 12, 0))
	seedCard(t, b, "System", localAt(2026, 12, 2, 12, 0), localAt(2026, 12, 2, 13, 0))

	snap := b.statusPanelSnapshot(context.Background())
	if !snap.ShowSummary || snap.ShowProgressBar || snap.ShowDistraction {
		t.Fatalf("no-goal summary flags unexpected: %+v", snap)
	}
	if snap.FocusCaption != defaultStatusItemLabels().PanelTracked {
		t.Fatalf("focusCaption = %q, want %q", snap.FocusCaption, defaultStatusItemLabels().PanelTracked)
	}
	if snap.FocusValue != "2 小时 30 分钟" {
		t.Fatalf("focusValue = %q, want 2 小时 30 分钟", snap.FocusValue)
	}
}

func TestStatusPanelPrioritizesAndTruncatesPlansToThree(t *testing.T) {
	system := fake.NewSystem()
	store := openTestStore(t, t.TempDir(), false)
	// Now is 11:00 on 2026-12-02.
	b := newBackend(fixedClock{now: localAt(2026, 12, 2, 11, 0)}, system, store, true, true)

	doneEarly, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-12-02", Start: "08:00", End: "08:45", Title: "Early done"})
	if err != nil {
		t.Fatal(err)
	}
	doneLate, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-12-02", Start: "09:00", End: "10:00", Title: "Morning standup"})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.SetPlanBlockStatus(doneEarly, storage.PlanStatusDone); err != nil {
		t.Fatal(err)
	}
	if err := b.SetPlanBlockStatus(doneLate, storage.PlanStatusDone); err != nil {
		t.Fatal(err)
	}
	activeID, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-12-02", Start: "10:30", End: "12:00", Title: "API wiring"})
	if err != nil {
		t.Fatal(err)
	}
	upcomingID, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-12-02", Start: "14:00", End: "15:30", Title: "Code review"})
	if err != nil {
		t.Fatal(err)
	}

	snap := b.statusPanelSnapshot(context.Background())
	if snap.PlanCountText != "2 / 4" {
		t.Fatalf("planCountText = %q, want 2 / 4", snap.PlanCountText)
	}
	if len(snap.Plans) != 3 {
		t.Fatalf("len(plans) = %d, want 3", len(snap.Plans))
	}
	if snap.Plans[0].ID != activeID || !snap.Plans[0].Active || snap.Plans[0].Badge != defaultStatusItemLabels().PanelPlanActive {
		t.Fatalf("first plan = %+v, want active %d", snap.Plans[0], activeID)
	}
	if snap.Plans[1].ID != upcomingID || snap.Plans[1].Active || snap.Plans[1].Badge != "" {
		t.Fatalf("second plan = %+v, want upcoming %d", snap.Plans[1], upcomingID)
	}
	if snap.Plans[2].ID != doneLate || snap.Plans[2].Status != storage.PlanStatusDone {
		t.Fatalf("third plan = %+v, want latest done %d", snap.Plans[2], doneLate)
	}
	if snap.MorePlansText != "还有 1 项 · 在 Daygo 中查看" {
		t.Fatalf("morePlansText = %q", snap.MorePlansText)
	}
	if !snap.CanTogglePlans {
		t.Fatal("writable owner must allow toggling plans")
	}
}

func TestStatusPanelTogglePlanRefreshesAndBlocksReadOnly(t *testing.T) {
	dir := t.TempDir()
	system := fake.NewSystem()
	store := openTestStore(t, dir, false)
	b := newBackend(fixedClock{now: localAt(2026, 9, 12, 10, 0)}, system, store, true, true)
	emitter := &recordingEmitter{}
	b.emitter = emitter

	id, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-09-12", Start: "09:30", End: "11:00", Title: "Write tests"})
	if err != nil {
		t.Fatal(err)
	}
	// Before the panel has been opened once, SetStatusItemLabels does not push.
	if _, calls := system.StatusPanel(); calls != 0 {
		t.Fatalf("unexpected background panel push before open: %d", calls)
	}
	session := b.openStatusPanel(context.Background(), 1)
	if err := b.pushStatusPanel(session); err != nil {
		t.Fatal(err)
	}
	if err := b.toggleStatusPanelPlan(session, "2026-09-12", id, storage.PlanStatusPlanned); err != nil {
		t.Fatal(err)
	}
	snap, calls := system.StatusPanel()
	if calls != 2 || snap.PlanCountText != "1 / 1" || len(snap.Plans) != 1 || snap.Plans[0].Status != storage.PlanStatusDone {
		t.Fatalf("after toggle done: calls=%d snap=%+v", calls, snap)
	}
	if emitter.count(EventPlanUpdated) < 2 {
		t.Fatalf("expected plan:updated event on toggle")
	}
	if err := b.toggleStatusPanelPlan(session, "2026-09-12", id, storage.PlanStatusDone); err != nil {
		t.Fatal(err)
	}
	snap, _ = system.StatusPanel()
	if snap.PlanCountText != "0 / 1" || snap.Plans[0].Status != storage.PlanStatusPlanned {
		t.Fatalf("after toggle planned: snap=%+v", snap)
	}

	// Second instance on the same directory opens connection-level read-only.
	roStore := openTestStore(t, dir, false)
	ro := newBackend(fixedClock{now: localAt(2026, 9, 12, 10, 0)}, fake.NewSystem(), roStore, false, false)
	roSnap := ro.statusPanelSnapshot(context.Background())
	if roSnap.CanTogglePlans {
		t.Fatal("read-only instance must not advertise plan toggling")
	}
	err = ro.toggleStatusPanelPlan(ro.openStatusPanel(context.Background(), 1), "2026-09-12", id, storage.PlanStatusPlanned)
	var public *apperr.Error
	if !errors.As(err, &public) || public.Code != apperr.NotCaptureOwner {
		t.Fatalf("read-only toggle error = %v, want not_capture_owner", err)
	}
}

func TestStatusPanelHandlesNilStoreAndDurationFormatting(t *testing.T) {
	b := newBackend(fixedClock{now: localAt(2026, 12, 2, 10, 0)}, fake.NewSystem(), nil, false, false)
	snap := b.statusPanelSnapshot(context.Background())
	if snap.ShowSummary || len(snap.Plans) != 0 || snap.DayBadge != "今日 12/02" {
		t.Fatalf("nil-store snapshot unexpected: %+v", snap)
	}
	for _, tc := range []struct {
		minutes float64
		want    string
	}{
		{-5, "0 分钟"},
		{0, "0 分钟"},
		{18, "18 分钟"},
		{60, "1 小时"},
		{195, "3 小时 15 分钟"},
		{240, "4 小时"},
	} {
		if got := formatPanelDuration(tc.minutes, defaultStatusItemLabels()); got != tc.want {
			t.Fatalf("formatPanelDuration(%v) = %q, want %q", tc.minutes, got, tc.want)
		}
	}
}

func TestStatusPanelFulfilledAndOverBudgetFlags(t *testing.T) {
	system := fake.NewSystem()
	store := openTestStore(t, t.TempDir(), false)
	b := newBackend(fixedClock{now: localAt(2026, 12, 2, 18, 0)}, system, store, true, true)
	seedPlanCategory(t, b, "cat-work", "Work")
	workID := categoryIDByName(t, b, "Work")
	distractID := categoryIDByName(t, b, "Distraction")
	seedCard(t, b, "Work", localAt(2026, 12, 2, 9, 0), localAt(2026, 12, 2, 12, 0))
	seedCard(t, b, "Work", localAt(2026, 12, 2, 12, 0), localAt(2026, 12, 2, 14, 0))
	seedCard(t, b, "Distraction", localAt(2026, 12, 2, 14, 0), localAt(2026, 12, 2, 15, 0))
	if err := b.SaveDayGoal(DayGoalDTO{
		Day:                     "2026-12-02",
		FocusTargetMinutes:      240,
		DistractionLimitMinutes: 30,
		FocusCategories:         []GoalCategoryRefDTO{{CategoryID: workID, Name: "Work"}},
		DistractionCategories:   []GoalCategoryRefDTO{{CategoryID: distractID, Name: "Distraction"}},
	}); err != nil {
		t.Fatal(err)
	}
	snap := b.statusPanelSnapshot(context.Background())
	if snap.FocusProgress != 1 || !snap.FocusFulfilled || !snap.DistractionOver {
		t.Fatalf("expected clamped fulfilled focus and over-limit distraction, got %+v", snap)
	}
	if snap.FocusValue != "5 小时 / 4 小时" || snap.DistractionValue != "1 小时" {
		t.Fatalf("values = focus:%q distraction:%q", snap.FocusValue, snap.DistractionValue)
	}
}

func TestStatusPanelDoesNotLeakMidnightBoundary(t *testing.T) {
	// Sanity check around 04:00 transition.
	system := fake.NewSystem()
	store := openTestStore(t, t.TempDir(), false)
	b := newBackend(fixedClock{now: time.Date(2026, 12, 2, 4, 0, 0, 0, time.Local)}, system, store, true, true)
	snap := b.statusPanelSnapshot(context.Background())
	if snap.DayBadge != "今日 12/02" {
		t.Fatalf("04:00 badge = %q, want 今日 12/02", snap.DayBadge)
	}
}

func TestStatusPanelDistractionUsesOnlyGoalCategories(t *testing.T) {
	b, _, _ := planBackend(t)
	seedPlanCategory(t, b, "custom", "Custom distraction")
	seedCard(t, b, "Distraction", localAt(2026, 9, 12, 7, 0), localAt(2026, 9, 12, 8, 0))
	if err := b.SaveDayGoal(DayGoalDTO{
		Day: "2026-09-12", DistractionLimitMinutes: 30,
		DistractionCategories: []GoalCategoryRefDTO{{CategoryID: "custom"}},
	}); err != nil {
		t.Fatal(err)
	}
	snapshot := b.statusPanelSnapshot(context.Background())
	if snapshot.DistractionValue != "0 分钟" || snapshot.DistractionOver {
		t.Fatalf("unexpected goal progress: %+v", snapshot)
	}
}

func TestStatusPanelRejectsStaleAndCanceledPlanWrites(t *testing.T) {
	b, _, _ := planBackend(t)
	id, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-09-12", Start: "09:30", End: "11:00", Title: "Fixture"})
	if err != nil {
		t.Fatal(err)
	}
	session := b.openStatusPanel(context.Background(), 1)
	if err := b.SetPlanBlockStatus(id, storage.PlanStatusSkipped); err != nil {
		t.Fatal(err)
	}
	if err := b.toggleStatusPanelPlan(session, "2026-09-12", id, storage.PlanStatusPlanned); err == nil {
		t.Fatal("accepted a stale checkbox after another writer skipped the plan")
	}
	b.clock = fixedClock{now: localAt(2026, 9, 13, 4, 0)}
	if err := b.toggleStatusPanelPlan(session, "2026-09-12", id, storage.PlanStatusSkipped); err == nil {
		t.Fatal("accepted a checkbox after the logical day changed")
	}
	b.clock = fixedClock{now: localAt(2026, 9, 12, 10, 0)}
	b.closeStatusPanel(1)
	if err := b.toggleStatusPanelPlan(session, "2026-09-12", id, storage.PlanStatusSkipped); !errors.Is(err, context.Canceled) {
		t.Fatalf("closed panel toggle error = %v", err)
	}
	block, err := b.store().Plans().Get(context.Background(), id)
	if err != nil || block.Status != storage.PlanStatusSkipped {
		t.Fatalf("plan status after stale actions = %q, error = %v", block.Status, err)
	}
}

func TestStatusPanelOnlyRefreshesWhileOpen(t *testing.T) {
	b, system, _ := planBackend(t)
	first := b.openStatusPanel(context.Background(), 1)
	if err := b.pushStatusPanel(first); err != nil {
		t.Fatal(err)
	}
	b.closeStatusPanel(1)
	labels := defaultStatusItemLabels()
	labels.PanelToday = "Today {date}"
	if err := b.SetStatusItemLabels(labels); err != nil {
		t.Fatal(err)
	}
	if _, calls := system.StatusPanel(); calls != 1 {
		t.Fatalf("closed panel pushed %d snapshots", calls)
	}
	second := b.openStatusPanel(context.Background(), 2)
	b.closeStatusPanel(1)
	if err := b.pushStatusPanel(first); !errors.Is(err, context.Canceled) {
		t.Fatalf("superseded open error = %v", err)
	}
	if err := b.pushStatusPanel(second); err != nil {
		t.Fatal(err)
	}
	panel, calls := system.StatusPanel()
	if panel.DayBadge != "Today 09/12" || calls != 2 {
		t.Fatalf("reopened panel = %+v, pushes = %d", panel, calls)
	}
}

func TestStatusPanelOrdersDoneByCompletionTime(t *testing.T) {
	early := localAt(2026, 9, 12, 9, 0)
	late := localAt(2026, 9, 12, 15, 0)
	firstCompletion := localAt(2026, 9, 12, 16, 0)
	secondCompletion := localAt(2026, 9, 12, 17, 0)
	blocks := []storage.PlanBlock{
		{ID: 1, StartTs: early.Unix(), EndTs: early.Add(time.Hour).Unix(), Status: storage.PlanStatusDone, CompletedAt: &secondCompletion},
		{ID: 2, StartTs: late.Unix(), EndTs: late.Add(time.Hour).Unix(), Status: storage.PlanStatusDone, CompletedAt: &firstCompletion},
	}
	var snapshot platform.StatusPanelSnapshot
	populateStatusPanelPlans(&snapshot, blocks, late.Add(3*time.Hour).Unix(), localAt(2026, 9, 13, 4, 0), time.Local, defaultStatusItemLabels())
	if snapshot.Plans[0].ID != 1 {
		t.Fatalf("most recently completed plan = %d, want 1", snapshot.Plans[0].ID)
	}
}

func TestStatusPanelPlanNavigationIsTakenOnce(t *testing.T) {
	b, _, _ := planBackend(t)
	b.clock = fixedClock{now: localAt(2026, 9, 13, 3, 59)}
	session := b.openStatusPanel(context.Background(), 1)
	if !b.requestStatusPanelPlans(session.id) {
		t.Fatal("visible panel request rejected")
	}
	b.closeStatusPanel(session.id)
	if b.requestStatusPanelPlans(session.id) {
		t.Fatal("closed panel request accepted")
	}
	if day := b.TakeStatusPanelPlanDay(); day != "2026-09-12" {
		t.Fatalf("plan destination = %q", day)
	}
	if day := b.TakeStatusPanelPlanDay(); day != "" {
		t.Fatalf("plan destination replayed: %q", day)
	}
}

type statusPanelDelayedHost struct {
	*fake.System
	labelRead chan struct{}
	release   chan struct{}
}

func (h *statusPanelDelayedHost) SetStatusPanel(ctx context.Context, id uint64, panel platform.StatusPanelSnapshot) error {
	if panel.DayBadge == "Today 09/12" && len(panel.Plans) == 1 && panel.Plans[0].Status == storage.PlanStatusPlanned {
		close(h.labelRead)
		select {
		case <-h.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return h.System.SetStatusPanel(ctx, id, panel)
}

func TestStatusPanelSerializesLanguageAndPlanRefresh(t *testing.T) {
	b, system, _ := planBackend(t)
	host := &statusPanelDelayedHost{System: system, labelRead: make(chan struct{}), release: make(chan struct{})}
	b.system = host
	id, err := b.SavePlanBlock(PlanBlockInputDTO{Day: "2026-09-12", Start: "09:30", End: "11:00", Title: "Fixture"})
	if err != nil {
		t.Fatal(err)
	}
	session := b.openStatusPanel(context.Background(), 1)
	t.Cleanup(func() { b.closeStatusPanel(session.id) })
	labels := defaultStatusItemLabels()
	labels.PanelToday = "Today {date}"
	labelDone := make(chan error, 1)
	go func() { labelDone <- b.SetStatusItemLabels(labels) }()
	select {
	case <-host.labelRead:
	case <-time.After(time.Second):
		t.Fatal("language refresh did not reach the host")
	}

	toggleDone := make(chan error, 1)
	go func() {
		toggleDone <- b.toggleStatusPanelPlan(session, "2026-09-12", id, storage.PlanStatusPlanned)
	}()
	select {
	case err := <-toggleDone:
		close(host.release)
		t.Fatalf("toggle published while language snapshot was still in flight: %v", err)
	case <-time.After(30 * time.Millisecond):
		close(host.release)
	}
	if err := <-labelDone; err != nil {
		t.Fatal(err)
	}
	if err := <-toggleDone; err != nil {
		t.Fatal(err)
	}
	snapshot, _ := system.StatusPanel()
	if len(snapshot.Plans) != 1 || snapshot.Plans[0].Status != storage.PlanStatusDone || snapshot.DayBadge != "Today 09/12" {
		t.Fatalf("latest snapshot lost the completed plan or language: %+v", snapshot)
	}
}
