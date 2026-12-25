# API map: dates (slice 5, without locale formatting)

Source: precisekit 1.3.3, `modules/date/{index,business,iso-duration}.ts`, `modules/timezone`,
`entries/date.ts`. Go packages `date` and `timezone`.

A JavaScript `Date` is a `time.Time`. What the original reads in the zone of the host, `date`
reads in the Location of the `time.Time` (the first argument when there are two). The current
time is always an argument.

## date

| Upstream | Go | Notes |
|---|---|---|
| `parseISO` | `ParseISO(s, loc)` | |
| `WeekOptions` | `first time.Weekday` argument | |
| `DateNowOptions` | `now time.Time` argument | required |
| `DateInterval` | `Interval` | |
| `addDays`, `subDays`, `addWeeks`, `subWeeks`, `addMonths`, `subMonths`, `addYears`, `subYears` | `AddDays` … `SubYears` | |
| `startOfDay`, `endOfDay`, `startOfMonth`, `endOfMonth`, `startOfYear`, `endOfYear` | `StartOfDay` … `EndOfYear` | |
| `startOfWeek`, `endOfWeek` | `StartOfWeek`, `EndOfWeek` | |
| `startOfISOWeek`, `endOfISOWeek` | `StartOfISOWeek`, `EndOfISOWeek` | |
| `differenceInCalendarDays`, `differenceInDays`, `differenceInCalendarMonths`, `differenceInMonths`, `differenceInYears` | same names | `(start, end)`, result `end - start`; upstream takes `(later, earlier)` |
| `isBefore`, `isAfter`, `isEqualDate` | replaced: `Time.Before`, `Time.After`, `Time.Equal` | |
| `isSameDay`, `isSameMonth`, `isSameYear` | `IsSameDay`, `IsSameMonth`, `IsSameYear` | |
| `isToday`, `isYesterday`, `isTomorrow` | `IsToday`, `IsYesterday`, `IsTomorrow` | |
| `isWithinInterval` | `Interval.Contains` | |
| `clampDate` | `Interval.Clamp` | |
| `IntervalOverlapOptions`, `areIntervalsOverlapping` | `Interval.Overlaps(other, inclusive)` | |
| `EachDayOptions`, `eachDayOfInterval` | `Interval.Days(step)`, `MaxDays` | |
| `getDaysInMonth`, `getDayOfYear`, `isLeapYear` | `DaysInMonth`, replaced: `Time.YearDay`, `IsLeapYear` | |
| `CalendarDateInput`, `CalendarDateResult` | `string` | |
| `BusinessCalendarOptions` | `Calendar` | |
| `isBusinessDay`, `addBusinessDays`, `differenceInBusinessDays`, `nextBusinessDay`, `previousBusinessDay`, `listBusinessDays` | methods of `Calendar` | |
| `isValidCalendarDate`, `compareCalendarDates` | `IsValidCalendarDate`, `CompareCalendarDates` | |
| `addCalendarDays`, `subCalendarDays`, `addCalendarMonths`, `subCalendarMonths`, `addCalendarYears`, `subCalendarYears`, `differenceInCalendarDateDays` | same names | `differenceInCalendarDateDays` takes `(start, end)`; upstream `(later, earlier)` |
| `IsoDurationParts` | `Duration` | |
| `parseIsoDuration`, `formatIsoDuration` | `ParseISODuration`, `Duration.Format` | |
| `isValidDate`, `formatDate`, `formatRelativeTime` and their types (`DateInput`, `FormatLocale`, `DateFnsLikeLocale`, `FormatDateOptions`, `RelativeTimeOptions`) | deferred to the locale slice | `formatter/date*.ts` |
| `hasErrorCode`, `getErrorCode`, `getErrorArgument`, `PreciseKitErrorCode` | replaced: `errors.Is` with the sentinels of `errs` | |

## timezone

| Upstream | Go | Notes |
|---|---|---|
| `ZonedDateTimeParts` | `Parts` | |
| `ZonedWallTimeParts`, `ZonedWallTimeInput` | `Wall`, `ParseWall` | |
| `TimeZoneDisambiguation`, `ZonedTimeToUtcOptions` | `Disambiguation` | |
| `utcToZonedParts`, `zonedTimeToUtc` | `UTCToZonedParts`, `ZonedTimeToUTC` | |
| `isTimeZone` | `IsTimeZone`, `Location` | |
| `getTimeZoneOffset`, `TimeZoneOffsetOptions`, `TimeZoneOffsetUnit`, `TimeZoneOffsetDirection` | `Offset` returns a `time.Duration` east of UTC | divide for a unit, negate for `native` |
| `startOfDayInTimeZone`, `endOfDayInTimeZone`, `toCalendarDateInTimeZone` | `StartOfDay`, `EndOfDay`, `CalendarDate` | |
| `getTimeZoneName`, `TimeZoneNameStyle`, `formatInTimeZone` | deferred to the locale slice | they format through `Intl` |
| `hasErrorCode`, `getErrorCode`, `getErrorArgument`, `PreciseKitErrorCode` | replaced: `errors.Is` | |

## Fixed, differs from upstream

- `ParseISO` reads the fraction of a time exactly; upstream can lose a millisecond
  (`1970-01-01T00:00:08.024+00:00` reads as `…08.023`).
- `ParseISO` refuses offsets of 24 hours or more, times past 24:00 such as `24.5`, week 53 of
  a year of 52 weeks, and a date ending in `-` such as `2026-`.
- `ParseISO` refuses an offset it cannot read (`…T10:00+5`) and text after `Z`; upstream
  reads both as UTC.
- `EndOfDay`, and the other ends of periods, take the last pass of a repeated last hour, in
  `date` and in `timezone`. Upstream `endOfDay` in America/Santiago on 2026-04-04 is one hour
  before the next `startOfDay`; `endOfDayInTimeZone` is short where clocks went back from just
  past midnight (America/Goose_Bay, 2010-11-06).
- The end of a day whose last millisecond clocks skip is the millisecond before the jump
  (America/Nuuk, 2026-03-28); upstream `endOfDay` and `endOfWeek` return a time of the next day.
- The start of a week, month or year is midnight of that date even when the given day began
  after a gap (America/Havana, 2026-03-08), and the end of a period whose last date clocks skip
  whole is the end of the date before (Pacific/Kiritimati, 31 December 1994). Upstream keeps the
  given day's first time in the one case and returns a time of the next day in the other.
- `Duration.Format` writes numbers in full. Upstream writes `1e+21` and `1e-7`, which
  `parseIsoDuration` rejects.

## Upstream behaviour ported as is

1. Local shifts take the first pass of a repeated hour, even for a shift of zero from the
   second pass.
2. `endOfDayInTimeZone` on the last day JavaScript can hold reports a wrong argument type.

## Accepted differences (need approval)

- The `DifferenceIn…` functions take `(start, end)` and return `end - start`, like
  `Calendar.DifferenceInBusinessDays`; upstream takes `(later, earlier)`. The `time.Time` ones
  read both in the Location of `start`.
- Text that names no `YYYY-MM-DD` date is `errs.ErrInvalidFormat`, as for every other text that
  cannot be parsed; upstream reports `ERR_INVALID_ARG_VALUE`.
- Inputs are `time.Time`, not `Date | string | number`: the fallback to `new Date(string)` for
  text that `parseISO` rejects is gone, and an invalid date cannot be passed.
- No defaults from the host: `now`, the date and the zone name are arguments.
- Zone names that ICU knows and Go's database lacks are refused: `ACT`, `AET`, `AGT`, `ART`,
  `AST`, `BET`, `BST`, `CAT`, `CNT`, `CST`, `CTT`, `EAT`, `ECT`, `IET`, `IST`, `JST`, `MIT`,
  `NET`, `NST`, `PLT`, `PNT`, `PRT`, `PST`, `SST`, `VST`, `US/Pacific-New`,
  `Canada/East-Saskatchewan`, `SystemV/AST4` (the list probed, not necessarily every one).
  The parity recording leaves them out.
- Where the wall-clock time in a zone is past the last date of the original, it answers `NaN`;
  Go returns an error.
- `Duration.Sign` 0 means 1, so that the zero value works; upstream rejects `sign: 0`.

## Time zone database

The recordings come from Node 26.15.1 with tz 2026e. Go 1.27.5 carries 2026c. The parity tests
read Go's copy, and no recorded result differs. At run time Go reads the database of the
operating system, so results can differ between hosts whose databases differ. The packages
embed none: a program for hosts without one has to `import _ "time/tzdata"` in its main
package or be built with `-tags timetzdata`. The zone name table is generated from Go's copy:
names added after 2026c are refused.

## Not covered

- The host zone: upstream `date` results depend on it, so each call was recorded under one of
  nine zones (UTC, Asia/Ho_Chi_Minh, Asia/Bangkok, America/New_York, Europe/London,
  America/Havana, America/Santiago, Australia/Lord_Howe, Pacific/Apia). Other zones have no
  recorded results for `date`.
- Instants with a fraction of a millisecond: the original has none.
- Six recorded calls of each instant function in `timezone` are past the last date (see above).
