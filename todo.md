# habitctl - Feature Roadmap & TODO

## UI/UX

### Core Layout

```
┌─────────────────────────────────────────────────────────────────┐
│ habitctl - Today's Habits                    Streak: 12 days    │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│ HEALTH                                                           │
│ > [x] Drink water (8 glasses)           [████████] 8/8  >>>14d │
│   [ ] Exercise (30 min)                 [████----] 20/30   >>7d │
│   [ ] Meditate (10 min)                 [--------] 0/10     >3d │
│                                                                  │
│ LEARNING                                                         │
│   [ ] Study math (1 hour)               [--------] 0/60      0d │
│   [x] Read book (30 pages)              [██████--] 22/30    >5d │
│                                                                  │
│ PRODUCTIVITY                                                     │
│   [ ] Write code (2 hours)              [████----] 45/120    2d │
│                                                                  │
├─────────────────────────────────────────────────────────────────┤
│ [Today] [Week] [Stats] [Habits] [Settings]                      │
│                                                                  │
│ ↑/↓ navigate • space toggle • e edit • + add • tab switch view │
└─────────────────────────────────────────────────────────────────┘
```

### Stats View - GitHub-Style Heatmap

```
┌─────────────────────────────────────────────────────────────────┐
│ habitctl - Stats: Exercise                      Current Streak: 7│
├─────────────────────────────────────────────────────────────────┤
│     Jan   Feb   Mar   Apr   May   Jun   Jul   Aug   Sep   Oct   │
│ Mon ░░█░█ ░░░░░ █░░██ ░░██░ ░░░██ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│ Tue ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│ Wed ░░░░█ ░░░░░ ░░░░░ ░░░░█ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│ Thu ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│ Fri ░░░░█ ░░░░░ █░░█░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│ Sat ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│ Sun ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░ ░░░░░│
│                                                                  │
│ ░ 0%   ▒ 1-50%   ▓ 51-99%   █ 100%                              │
│                                                                  │
│ Selected: March 15, 2025                                         │
│ Completed: 45/60 min (75%)                                       │
│ Best streak: 21 days (Feb 10 - Mar 3)                           │
│                                                                  │
│ [All Habits] [Health] [Learning] [Productivity]                 │
├─────────────────────────────────────────────────────────────────┤
│ [Today] [Week] [Stats] [Habits] [Settings]                      │
│                                                                  │
│ ←/→ scroll months • h/l select habit • enter view details       │
└─────────────────────────────────────────────────────────────────┘
```

### Key UI Components

1. **Multi-View Navigation**
   - Today: Current day's habits
   - Week: 7-day overview with calendar grid
   - Stats: GitHub-style contribution heatmap, streaks, completion rates
   - Habits: Manage all habits (add/edit/delete)
   - Settings: Configure app preferences

2. **Habit Display**
   - Category headers with color coding
   - Progress bars for measurable goals
   - Streak indicators (chevrons + day count: >>>14d, >>7d, >3d)
   - Visual completion status

3. **GitHub-Style Heatmap (Contribution Grid)**
   - Year view: 52 weeks × 7 days grid showing habit activity
   - Color intensity: darker = more complete (0%, 25%, 50%, 75%, 100%)
   - Month labels across top
   - Day labels on left (M/W/F or all days)
   - Hover/select to see details for specific day
   - Show multiple habits or aggregate view
   - Terminal-friendly: use box drawing chars (█ ▓ ▒ ░) or colored blocks

4. **Input Methods**
   - Boolean toggle (space bar)
   - Numeric input for counts (e.g., "30 pages")
   - Time tracking (start/stop timer or manual entry)

## Phase 1: Core Functionality (MVP+)

### Data Model & Persistence

- [ ] Create habit types (boolean, numeric, duration, count)
- [ ] Define habit structure with goals and metadata
- [ ] Implement category system
- [ ] Add streak calculation logic
- [ ] Create data persistence layer (JSON/SQLite)
- [ ] Add habit history tracking

### Enhanced Data Structures

- [ ] Habit struct with type, goal, category, created date
- [ ] Daily log entry struct (date, value, completed)
- [ ] Category struct with name and color
- [ ] Streak calculation from history
- [ ] Weekly/monthly aggregation logic

### File Structure

- [ ] Create `internal/storage` package for data persistence
- [ ] Create `internal/habits` package for habit types
- [ ] Create `internal/stats` package for streak/analytics
- [ ] Add config file support (~/.config/habitctl/)

## Phase 2: Enhanced UI

### Today View

- [ ] Group habits by category
- [ ] Show progress bars for measurable habits
- [ ] Display current streak per habit
- [ ] Add completion percentage for the day
- [ ] Color-code categories

### Week View

- [ ] 7-day calendar grid
- [ ] Show completion status per day
- [ ] Highlight current day
- [ ] Navigate between weeks
- [ ] Quick view of patterns

### Stats View (GitHub-Style Heatmap)

- [ ] **Primary: Contribution-style heatmap grid**
  - [ ] Year view (52 weeks × 7 days)
  - [ ] Color/shade intensity based on completion %
  - [ ] Month labels across top
  - [ ] Selectable date cells for detail view
  - [ ] Per-habit or aggregate view toggle
  - [ ] Navigate through time (scroll left/right for history)
- [ ] Overall completion rate
- [ ] Longest streaks per habit
- [ ] Current streaks
- [ ] Weekly/monthly trends
- [ ] Best/worst days analysis
- [ ] Zoom levels: year/quarter/month views

### Habit Management View

- [ ] List all habits
- [ ] Add new habit with form
- [ ] Edit existing habits
- [ ] Delete habits (with confirmation)
- [ ] Archive completed long-term goals
- [ ] Reorder habits

## Phase 3: Advanced Features

### Habit Types & Goals

- [ ] Boolean habits (done/not done)
- [ ] Duration habits (track minutes/hours)
- [ ] Count habits (track number of times)
- [ ] Numeric habits (track measurable values)
- [ ] Composite goals (daily, weekly, monthly targets)

### Time Tracking

- [ ] Built-in timer for duration habits
- [ ] Manual time entry
- [ ] Timer notifications (if terminal supports)
- [ ] Pause/resume functionality

### Categories & Organization

- [ ] Predefined categories (Health, Learning, Productivity, etc.)
- [ ] Custom categories
- [ ] Category-based filtering
- [ ] Color themes per category
- [ ] Category statistics

### Long-term Goals

- [ ] Weekly goal tracking
- [ ] Monthly goal tracking
- [ ] Yearly milestones
- [ ] Goal progress visualization
- [ ] Goal completion celebrations

## Phase 4: Polish & Quality of Life

### User Experience

- [ ] Onboarding tutorial/welcome screen
- [ ] Quick add habit (minimal input)
- [ ] Habit templates (common habits)
- [ ] Keyboard shortcuts reference
- [ ] Confirmation dialogs for destructive actions
- [ ] Undo last action
- [ ] Search/filter habits

### Data & Analytics

- [ ] Export data (CSV, JSON)
- [ ] Import data
- [ ] Backup/restore
- [ ] Data integrity checks
- [ ] Migration support for updates

### Customization

- [ ] Configurable key bindings
- [ ] Theme customization
- [ ] Date/time format preferences
- [ ] First day of week setting
- [ ] Default habit settings

### Performance & Reliability

- [ ] Lazy loading for large datasets
- [ ] Database indexing
- [ ] Error handling and recovery
- [ ] Logging for debugging
- [ ] Data validation

## Phase 5: Future Enhancements

### Advanced Analytics

- [ ] Correlation analysis (habit relationships)
- [ ] Productivity insights
- [ ] Suggested habit adjustments
- [ ] Trend predictions
- [ ] Personal bests tracking

### Social & Motivation

- [ ] Achievements/badges system (text-based: [IRON WILL], [CENTURY], [PERFECT WEEK])
- [ ] Motivational quotes (optional, can be disabled)
- [ ] Progress milestones (30d, 100d, 365d streaks)
- [ ] Sharing progress (export text art or images)

### Integrations

- [ ] Calendar integration (iCal export)
- [ ] Sync with cloud storage (optional)
- [ ] API for third-party integrations
- [ ] Mobile companion app data sync

### Smart Features

- [ ] Habit suggestions based on patterns
- [ ] Optimal timing recommendations
- [ ] Rest day suggestions
- [ ] Difficulty adjustment recommendations

## Technical Debt & Maintenance

- [ ] Add comprehensive unit tests
- [ ] Add integration tests
- [ ] Set up CI/CD pipeline
- [ ] Documentation for contributors
- [ ] API documentation
- [ ] Performance benchmarks
- [ ] Security audit for data storage

## UI/UX Design Principles

1. **Minimalist**: Clean interface, no clutter
2. **Keyboard-first**: Everything accessible via keyboard
3. **Fast**: Instant feedback, no delays
4. **Informative**: Clear progress indicators
5. **Motivating**: Streaks and progress visible (GitHub-style heatmap!)
6. **Flexible**: Support different habit types
7. **Reliable**: Data never lost
8. **Accessible**: Clear text, good contrast

## Implementation Notes: GitHub-Style Heatmap

### Terminal Rendering Options

**Option 1: Block characters with shading**

```
░ (U+2591) - Light shade (0% or no data)
▒ (U+2592) - Medium shade (1-50%)
▓ (U+2593) - Dark shade (51-99%)
█ (U+2588) - Full block (100%)
```

**Option 2: Colored blocks (requires 256-color terminal)**

```
Use lipgloss color scales:
- Green scale: #ebedf0 -> #9be9a8 -> #40c463 -> #30a14e -> #216e39
- Match GitHub's actual colors for familiarity
- Fallback to shading characters for limited terminals
```

**Option 3: Combination approach**

```
Use both color AND shading for maximum clarity:
- Background colors for broad visual pattern
- Block characters for precise detail
- Works in both color and monochrome terminals
```

### Data Structure for Heatmap

```go
type HeatmapData struct {
    StartDate  time.Time
    EndDate    time.Time
    DailyStats map[string]float64 // date -> completion percentage
}
```

### Streak Indicators

Use chevrons to indicate "heat" levels:

```
>>>14d - Hot streak (14+ days) - colored red/orange
 >>7d  - Warm streak (7-13 days) - colored yellow
  >3d  - Building (3-6 days) - colored green
   0d  - No streak - default color
```

Alternative styles:

- Brackets: `[14d]`, `(7d)`, `<3d>`
- Stars: `***14d`, `**7d`, `*3d`
- Pipes: `|||14d`, `||7d`, `|3d`
- Just number with color: `14d` (colored differently)

## Notes

- Keep the systemctl/service theme throughout (start/stop for timers, status for habits)
- Use consistent color scheme (consider colorblind-friendly palettes)
- Terminal limitations: work within 80x24 minimum, but optimize for modern terminals
- Make it feel rewarding - celebrate streaks and completions
- Privacy-first: all data stored locally by default
- Heatmap should be the centerpiece of the Stats view
- **No emojis**: Use ASCII art, box drawing chars, and color for visual feedback
