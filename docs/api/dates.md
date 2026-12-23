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
| `differenceInCalendarDays`, `differenceInDays`, `differenceInCalendarMonths`, `differenceInMonths`, `differenceInYears` | same names | |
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
| `addCalendarDays`, `subCalendarDays`, `addCalendarMonths`, `subCalendarMonths`, `addCalendarYears`, `subCalendarYears`, `differenceInCalendarDateDays` | same names | |
| `IsoDurationParts` | `Duration` | |
| `parseIsoDuration`, `formatIsoDuration` | `ParseDuration`, `Duration.Format` | |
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

## Upstream behaviour ported as is, for you to decide

1. `parseISO` can lose a millisecond: `1970-01-01T00:00:08.024+00:00` reads as `…08.023`.
2. `parseISO` reads an offset it does not understand as UTC (`…T10:00+5`), accepts offsets such
   as `+99:00`, ignores text after `Z`, accepts `24.5` hours, accepts week 53 in a year of 52
   weeks, and reads `2026-` as 1 January.
3. `endOfDay` (local) takes the first pass of a repeated last hour: in America/Santiago on
   2026-04-04 it is one hour before the next `startOfDay`. `timezone.EndOfDay` is right.
4. Local shifts take the first pass of a repeated hour, even for a shift of zero from the
   second pass.
5. `formatIsoDuration` writes very large and small numbers as `1e+21`, `1e-7`, which
   `parseIsoDuration` rejects.
6. `endOfDayInTimeZone` on the last day JavaScript can hold reports a wrong argument type.

## Accepted differences (need approval)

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
