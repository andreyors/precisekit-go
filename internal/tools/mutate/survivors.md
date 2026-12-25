# Surviving mutants

Every mutant that survived the last full run of `internal/tools/mutate`, with the reason no
test catches it. The reasons come from reading the code, one reason per group of sites; they
are not machine-checked. `internal/numarg`, `internal/paritytest`, `internal/tracetest`,
`internal/fuzztest` and `internal/uni/gen` have no tests of their own and are not listed.

## Judged equivalent

| Site | Mutation | Why no test can tell |
|---|---|---|
| `breaker/breaker.go:122:17` | `0` → `1` | value returned beside an error |
| `breaker/breaker.go:126:17` | `0` → `1` | value returned beside an error |
| `breaker/breaker.go:177:13` | `0` → `1` | the probe count is read only while half-open, and entering half-open resets it |
| `breaker/breaker.go:184:13` | `0` → `1` | the probe count is read only while half-open, and entering half-open resets it |
| `collection/collection.go:167:20` | `0` → `1` | set size hint |
| `collection/collection.go:327:62` | `1` → `2` | any negative precision means shortest form |
| `collection/collection.go:358:9` | `<` → `<=` | end == start gives an empty range in either direction |
| `collection/collection.go:390:21` | `<=` → `<` | a zero quotient gives a count of 0, the same empty slice |
| `csv/csv.go:41:10` | `0` → `1` | value returned beside an error |
| `csv/csv.go:170:11` | `<` → `<=` | 0 has already returned |
| `csv/csv.go:170:13` | `0` → `1` | 0 has already returned |
| `csv/csv.go:171:10` | `0` → `1` | value returned beside an error |
| `csv/csv.go:272:15` | `0` → `1` | value returned beside an error |
| `csv/csv.go:272:121` | `20` → `21` | value returned beside an error |
| `date/calendar.go:29:62` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/calendar.go:33:49` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/calendar.go:33:52` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/calendar.go:33:55` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/calendar.go:33:58` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/calendar.go:41:10` | `0` → `1` | value returned beside ok=false |
| `date/calendar.go:41:13` | `0` → `1` | value returned beside ok=false |
| `date/calendar.go:41:16` | `0` → `1` | value returned beside ok=false |
| `date/calendar.go:43:9` | `3` → `4` | spare array element |
| `date/calendar.go:47:12` | `0` → `1` | value returned beside ok=false |
| `date/calendar.go:47:15` | `0` → `1` | value returned beside ok=false |
| `date/calendar.go:47:18` | `0` → `1` | value returned beside ok=false |
| `date/calendar.go:60:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:71:37` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/calendar.go:170:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:170:13` | `0` → `1` | value returned beside an error |
| `date/calendar.go:170:16` | `0` → `1` | value returned beside an error |
| `date/calendar.go:182:12` | `7` → `8` | spare array element |
| `date/calendar.go:272:12` | `<` → `<=` | an amount of 0 runs no step |
| `date/calendar.go:272:14` | `0` → `1` | an amount of 0 runs no step |
| `date/calendar.go:277:11` | `>` → `>=` | step is never 0 here |
| `date/calendar.go:283:12` | `<` → `<=` | the amount is never 0 here, so both comparisons agree |
| `date/calendar.go:283:14` | `0` → `1` | the amount is never 0 here, so both comparisons agree |
| `date/calendar.go:308:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:308:13` | `0` → `1` | value returned beside an error |
| `date/calendar.go:311:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:311:13` | `0` → `1` | value returned beside an error |
| `date/calendar.go:322:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:324:7` | `<=` → `<` | equal days count 0 either way |
| `date/calendar.go:339:52` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/duration.go:62:10` | `++` → `--` | the counter or index is only compared with its start value |
| `date/duration.go:64:11` | `++` → `--` | the counter or index is only compared with its start value |
| `date/duration.go:74:72` | `1` → `2` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/duration.go:74:76` | `64` → `65` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/duration.go:87:13` | `++` → `--` | the counter or index is only compared with its start value |
| `date/duration.go:103:11` | `1` → `2` | the counter or index is only compared with its start value |
| `date/duration.go:134:50` | `1` → `2` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/local.go:33:38` | `48` → `49` | no zone has two transitions inside the widened window |
| `date/local.go:33:77` | `48` → `49` | no zone has two transitions inside the widened window |
| `date/local.go:44:29` | `48` → `49` | no zone has two transitions inside the widened window |
| `date/local.go:77:43` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:77:46` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:77:49` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:77:52` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:77:55` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:92:12` | `>` → `>=` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:92:30` | `<` → `<=` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:104:14` | `300_000_000` → `300000001` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:105:14` | `10_000_000` → `10000001` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:120:35` | `/` → `*` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:120:36` | `7` → `8` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:140:37` | `/` → `*` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:140:38` | `12` → `13` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:182:10` | `0` → `1` | value returned beside an error |
| `date/local.go:297:44` | `>` → `>=` | sign is only -1 or 1; an exact hit keeps the count |
| `date/local.go:297:80` | `<` → `<=` | sign is only -1 or 1; an exact hit keeps the count |
| `date/local.go:297:82` | `0` → `1` | sign is only -1 or 1; an exact hit keeps the count |
| `date/local.go:434:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:441:50` | `0` → `1` | the time of day does not change the week number |
| `date/local.go:441:53` | `0` → `1` | the time of day does not change the week number |
| `date/local.go:441:56` | `0` → `1` | the time of day does not change the week number |
| `date/local.go:441:59` | `0` → `1` | the time of day does not change the week number |
| `date/local.go:443:11` | `0` → `1` | value returned beside ok=false |
| `date/local.go:457:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:476:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:478:13` | `3` → `4` | spare array element |
| `date/local.go:482:73` | `1` → `2` | the pattern allows one separator in a field |
| `date/local.go:492:20` | `>` → `>=` | at 18 digits what follows is empty |
| `date/local.go:504:16` | `0` → `1` | every remainder is a multiple of 1000, as every unit is |
| `date/local.go:518:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:531:33` | `1` → `2` | any negative count means all pieces |
| `date/local.go:533:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:546:54` | `1` → `2` | the zone text is the whole suffix, so it occurs once |
| `date/local.go:550:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:561:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:568:11` | `0` → `1` | value returned beside ok=false |
| `date/local.go:575:11` | `0` → `1` | value returned beside ok=false |
| `date/local.go:602:35` | `0` → `1` | only the date fields of the base instant are replaced |
| `decimal/arithmetic.go:34:9` | `0` → `1` | value returned beside an error |
| `decimal/arithmetic.go:76:20` | `<` → `<=` | a zero sum has already returned |
| `decimal/arithmetic.go:76:22` | `0` → `1` | a zero sum has already returned |
| `decimal/arithmetic.go:129:24` | `<=` → `<` | shortcut boundary: both paths give the same digits |
| `decimal/arithmetic.go:133:18` | `1` → `2` | shortcut boundary: both paths give the same digits |
| `decimal/arithmetic.go:135:10` | `<=` → `<` | shortcut boundary: both paths give the same digits |
| `decimal/arithmetic.go:135:32` | `1` → `2` | shortcut boundary: both paths give the same digits |
| `decimal/decimal.go:41:8` | `0` → `1` | a one-element array of funcs forbids == just as well; only the struct size changes |
| `decimal/decimal.go:76:34` | `1` → `2` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:90:9` | `>=` → `>` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:90:45` | `/` → `*` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:90:48` | `1` → `2` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:90:50` | `<=` → `<` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:167:16` | `\|\|` → `&&` | a shift by zero is the identity |
| `decimal/decimal.go:167:25` | `>=` → `>` | a shift by zero is the identity |
| `decimal/decimal.go:167:28` | `0` → `1` | a shift by zero is the identity |
| `decimal/decimal.go:194:13` | `>` → `>=` | a shift by zero is the identity |
| `decimal/decimal.go:196:13` | `>` → `>=` | a shift by zero is the identity |
| `decimal/decimal.go:206:11` | `<` → `<=` | the equal case is handled earlier or gives the same value |
| `decimal/decimal.go:215:8` | `<` → `<=` | the equal case is handled earlier or gives the same value |
| `decimal/decimal.go:233:13` | `>=` → `>` | the equal case is handled earlier or gives the same value |
| `decimal/decimal.go:233:16` | `0` → `1` | the equal case is handled earlier or gives the same value |
| `decimal/divide.go:42:23` | `1` → `2` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:42:46` | `-` → `+` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:44:11` | `>` → `>=` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:46:18` | `<` → `<=` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:46:20` | `0` → `1` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:57:11` | `1` → `2` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:125:10` | `<=` → `<` | a drop of 0 removes no digit |
| `decimal/divide.go:181:168` | `4` → `5` | value returned beside an error |
| `decimal/divide.go:181:169` | `*` → `/` | number inside an error message |
| `decimal/divide.go:199:48` | `<` → `<=` | a difference of exactly 0.5 is not reached by these estimates |
| `decimal/divide.go:205:35` | `64` → `65` | `strconv.ParseFloat` treats every bit size but 32 as 64 |
| `decimal/divide.go:212:10` | `0` → `1` | value returned beside an error |
| `decimal/divide.go:219:10` | `0` → `1` | value returned beside an error |
| `decimal/divide.go:233:41` | `2` → `3` | a wider interval or another working width: the result is rounded only once both bounds agree, so it is the same |
| `decimal/divide.go:234:14` | `Add` → `Sub` | 4n−4 units still exceed the error of the cuts, under 2n; for n = 1 the added 2 covers the one cut |
| `decimal/divide.go:234:42` | `4` → `5` | a wider interval or another working width: the result is rounded only once both bounds agree, so it is the same |
| `decimal/divide.go:240:35` | `4` → `5` | a wider interval or another working width: the result is rounded only once both bounds agree, so it is the same |
| `decimal/divide.go:240:58` | `2` → `3` | a wider interval or another working width: the result is rounded only once both bounds agree, so it is the same; the last pass is at the width limit either way |
| `decimal/divide.go:251:12` | `<=` → `<` | a drop of 0 removes no digit |
| `decimal/divide.go:251:15` | `0` → `1` | a drop of 0 removes no digit |
| `decimal/divide.go:263:39` | `<` → `<=` | the extra bit is 0 and nothing is squared |
| `decimal/divide.go:302:21` | `-` → `+` | padding past the width only makes the units finer; the error bound is relative to the coefficient, so it still holds |
| `decimal/divide.go:302:47` | `>` → `>=` | padding by no zeros is the identity |
| `decimal/divide.go:302:49` | `0` → `1` | a coefficient one digit short keeps coarser units: a wider interval, rounded only once both bounds agree |
| `decimal/divide.go:306:34` | `1` → `2` | a wider interval or another working width: the result is rounded only once both bounds agree, so it is the same |
| `decimal/divide.go:306:38` | `Add` → `Sub` | the padded coefficient makes the spread at least 4n+4 units, so 4n+2 still exceed the error of the cuts, under 2n |
| `decimal/divide.go:306:61` | `2` → `3` | a wider interval or another working width: the result is rounded only once both bounds agree, so it is the same |
| `decimal/encode.go:33:32` | `2` → `3` | capacity or size hint |
| `decimal/gcd.go:43:20` | `0` → `1` | value returned beside an error |
| `decimal/gcd.go:48:21` | `0` → `1` | value returned beside an error |
| `decimal/text.go:52:44` | `1` → `2` | any negative precision means shortest form |
| `decimal/text.go:99:10` | `0` → `1` | value returned beside an error |
| `decimal/text.go:101:10` | `0` → `1` | value returned beside an error |
| `internal/dectext/dectext.go:64:13` | `2000` → `2001` | a float64 is 0 or out of range long before exponent 2000 |
| `internal/dectext/dectext.go:64:23` | `2000` → `2001` | a float64 is 0 or out of range long before exponent 2000 |
| `internal/dectext/dectext.go:65:58` | `64` → `65` | bit size 65 acts as 64 |
| `internal/jsdata/jsdata.go:18:21` | `1` → `2` | IsInf tests only the sign of its second argument |
| `internal/jsdata/jsdata.go:20:22` | `1` → `2` | IsInf tests only the sign of its second argument |
| `internal/jsdata/jsdata.go:26:39` | `1` → `2` | any negative precision means shortest form |
| `internal/jsdata/jsdata.go:28:68` | `1` → `2` | any negative precision means shortest form |
| `internal/jsdata/jsdata.go:42:10` | `<` → `<=` | year 0 takes the four-digit branch above |
| `internal/jsdata/jsdata.go:42:12` | `0` → `1` | year 0 takes the four-digit branch above |
| `internal/jsdata/jsdata.go:82:73` | `1` → `2` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:100:12` | `>=` → `>` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:100:15` | `0xc2` → `195` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:100:28` | `<=` → `<` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:101:10` | `1` → `2` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:103:10` | `2` → `3` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:111:10` | `3` → `4` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/jsdata.go:120:8` | `<=` → `<` | same number of bytes consumed for every invalid sequence |
| `internal/jsdata/keys.go:14:10` | `0` → `1` | value returned beside ok=false |
| `internal/jsdata/keys.go:20:11` | `0` → `1` | value returned beside ok=false |
| `internal/jsdata/keys.go:43:12` | `1` → `2` | only the sign of a comparator is used |
| `internal/jsdata/keys.go:45:11` | `1` → `2` | only the sign of a comparator is used |
| `internal/tools/mutate/main.go:63:19` | `iota` → `(iota) + 1` | outcome values only need to stay distinct |
| `internal/tools/mutate/main.go:205:5` | `err == nil` → `!(err == nil)` | the go command sees the unresolved path too, so the overlay still matches |
| `internal/tools/mutate/main.go:205:9` | `==` → `!=` | the go command sees the unresolved path too, so the overlay still matches |
| `internal/tools/mutate/main.go:291:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:293:57` | `0o600` → `385` | temporary file mode, owner can still read and write |
| `internal/tools/mutate/main.go:293:96` | `0o600` → `385` | temporary file mode, owner can still read and write |
| `internal/tools/mutate/main.go:294:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:301:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:309:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:317:9` | `0` → `1` | value returned beside an error |
| `internal/uni/grapheme.go:42:8` | `<` → `<=` | the extra pass reads an empty rune and adds 0 bytes |
| `internal/uni/grapheme.go:103:34` | `2` → `3` | a cluster never holds more than two regional indicators |
| `internal/uni/norm.go:97:24` | `<` → `<=` | guarded or empty segment; -1 and -2 are the same sentinel |
| `internal/uni/norm.go:102:10` | `>` → `>=` | guarded or empty segment; -1 and -2 are the same sentinel |
| `internal/uni/norm.go:112:14` | `1` → `2` | guarded or empty segment; -1 and -2 are the same sentinel |
| `internal/uni/norm.go:143:10` | `0` → `1` | value returned beside ok=false |
| `internal/uni/table.go:41:29` | `3` → `4` | the skipped byte of each offset is always zero |
| `internal/uni/word.go:56:75` | `==` → `!=` | an apostrophe not after a Hebrew letter stays inside a word only when a letter or digit follows, which marks the word again |
| `internal/uni/word.go:59:9` | `>` → `>=` | at the start of a segment the word status is already false |
| `internal/uni/word.go:65:30` | `>` → `>=` | at the start of a segment the word status is already false |
| `internal/whatwg/host.go:56:51` | `8` → `9` | the input length already bounds the value |
| `internal/whatwg/host.go:85:10` | `0` → `1` | value returned beside ok=false |
| `internal/whatwg/host.go:88:14` | `>` → `>=` | "0" reads as 0 in either radix |
| `internal/whatwg/host.go:95:11` | `0` → `1` | value returned beside ok=false |
| `internal/whatwg/host.go:97:38` | `1` → `2` | any value of 2^32 or more is refused |
| `internal/whatwg/host.go:97:41` | `32` → `33` | any value of 2^32 or more is refused |
| `internal/whatwg/host.go:161:41` | `16` → `17` | the input length already bounds the value |
| `internal/whatwg/host.go:190:20` | `1` → `2` | any negative start means no run was found |
| `internal/whatwg/host.go:191:16` | `<` → `<=` | the inner loop guards the index; no extra run can be longer |
| `internal/whatwg/host.go:191:18` | `8` → `9` | the inner loop guards the index; no extra run can be longer |
| `internal/whatwg/idna.go:67:11` | `>=` → `>` | a UTF-8 string with non-ASCII text has a lead byte above 0x80 |
| `internal/whatwg/idna.go:89:30` | `0` → `1` | a label starting with a mark or transparent character is refused anyway |
| `internal/whatwg/idna.go:104:8` | `>=` → `>` | a label starting with a mark or transparent character is refused anyway |
| `internal/whatwg/idna.go:104:11` | `0` → `1` | a label starting with a mark or transparent character is refused anyway |
| `internal/whatwg/punycode.go:14:26` | `72` → `73` | the first threshold clamps to the same value |
| `jsonsafe/jsonsafe.go:113:42` | `64` → `65` | bit size 65 acts as 64 |
| `jsonsafe/jsonsafe.go:167:11` | `1` → `2` | only the sign of a comparator is used |
| `jsonsafe/jsonsafe.go:169:10` | `1` → `2` | only the sign of a comparator is used |
| `jsonsafe/jsonsafe.go:171:9` | `0` → `1` | a stable sort treats 0 and 1 alike |
| `limit/bucket.go:54:22` | `0` → `1` | placeholder value, only checked to be finite |
| `limit/bucket.go:56:16` | `0` → `1` | placeholder value, only checked to be finite |
| `limit/bucket.go:137:58` | `>` → `>=` | refilling after zero time adds nothing |
| `limit/bucket.go:137:60` | `0` → `1` | refilling after zero time adds nothing |
| `limit/concurrency.go:38:23` | `0` → `1` | the cost of this waiter is never read |
| `limit/queue.go:25:63` | `1` → `2` | capacity or size hint |
| `limit/rate.go:63:22` | `0` → `1` | the cost of this waiter is never read |
| `locale/bytes.go:38:9` | `0` → `1` | value returned beside an error |
| `locale/bytes.go:86:25` | `1` → `2` | the rounding block below moves up one unit when the loop stops early |
| `locale/bytes.go:86:46` | `>=` → `>` | the rounding block below moves up one unit when the loop stops early |
| `locale/bytes.go:86:49` | `0` → `1` | the rounding block below moves up one unit when the loop stops early |
| `locale/bytes.go:142:85` | `0x20` → `33` | a unit with such a letter is refused with the same error later |
| `locale/bytes.go:142:90` | `<` → `<=` | a unit with such a letter is refused with the same error later |
| `locale/bytes.go:151:10` | `0` → `1` | value returned beside an error |
| `locale/bytes.go:154:10` | `0` → `1` | value returned beside an error |
| `locale/currency.go:49:10` | `0` → `1` | value returned beside an error |
| `locale/date.go:40:10` | `0` → `1` | value returned beside an error |
| `locale/date.go:50:50` | `0` → `1` | nanosecond field does not change the day number |
| `locale/date.go:69:26` | `1` → `2` | starts the downward search one year higher |
| `locale/date.go:127:21` | `1` → `2` | IsInf tests only the sign; any negative precision means shortest form |
| `locale/date.go:130:39` | `1` → `2` | IsInf tests only the sign; any negative precision means shortest form |
| `locale/date.go:132:38` | `1` → `2` | IsInf tests only the sign; any negative precision means shortest form |
| `locale/date.go:200:18` | `\|\|` → `&&` | digits and "_" are written unchanged whether grouped or not |
| `locale/date.go:200:23` | `>=` → `>` | digits and "_" are written unchanged whether grouped or not |
| `locale/date.go:200:35` | `<=` → `<` | digits and "_" are written unchanged whether grouped or not |
| `locale/date.go:222:13` | `&&` → `\|\|` | with long set, grouping any run keeps the text; without it, no P or p is left after the first pass |
| `locale/date.go:229:14` | `&&` → `\|\|` | a run of bytes that are not letters is written unchanged, grouped or not |
| `locale/date.go:239:19` | `4` → `5` | spare array element |
| `locale/date.go:240:19` | `4` → `5` | spare array element |
| `locale/date.go:241:19` | `4` → `5` | spare array element |
| `locale/date.go:251:8` | `<` → `<=` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:251:10` | `0` → `1` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:254:86` | `1` → `2` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:255:76` | `1` → `2` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:306:18` | `>` → `>=` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:306:20` | `1` → `2` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:444:63` | `64` → `65` | bit size 65 acts as 64 |
| `locale/digits.go:33:10` | `0` → `1` | value returned beside an error |
| `locale/digits.go:79:82` | `1` → `2` | -1 and -2 are the same "absent" sentinel |
| `locale/digits.go:83:83` | `1` → `2` | -1 and -2 are the same "absent" sentinel |
| `locale/digits.go:153:61` | `1` → `2` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:154:39` | `>` → `>=` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:198:14` | `>=` → `>` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:198:17` | `0` → `1` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:229:31` | `0` → `1` | value unused by the selected rounding priority or does not affect the magnitude |
| `locale/digits.go:233:39` | `0` → `1` | value unused by the selected rounding priority or does not affect the magnitude |
| `locale/duration.go:38:30` | `<` → `<=` | slicing to the full length changes nothing |
| `locale/duration.go:60:9` | `0` → `1` | value returned beside ok=false |
| `locale/duration.go:83:19` | `<` → `<=` | one extra zero digit of padding |
| `locale/duration.go:89:22` | `<` → `<=` | one extra zero digit of padding |
| `locale/duration.go:108:16` | `<` → `<=` | a total of 1e16 or more is refused anyway |
| `locale/duration.go:117:9` | `>=` → `>` | a total of 1e13 or more is refused anyway |
| `locale/duration.go:117:12` | `13` → `14` | a total of 1e13 or more is refused anyway |
| `locale/duration.go:118:12` | `0` → `1` | value returned beside ok=false |
| `locale/duration.go:122:8` | `<` → `<=` | a total of 1e13 or more is refused anyway |
| `locale/duration.go:122:10` | `13` → `14` | a total of 1e13 or more is refused anyway |
| `locale/intl.go:69:72` | `1` → `2` | "#" occurs once |
| `locale/intl.go:103:77` | `1` → `2` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:103:80` | `0` → `1` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:103:83` | `0` → `1` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:103:86` | `0` → `1` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:103:89` | `0` → `1` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:104:26` | `0` → `1` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:107:10` | `2101` → `2102` | any equivalent calendar year gives the same offset rules and difference |
| `locale/intl.go:142:14` | `0` → `1` | value returned beside an error |
| `locale/intl.go:146:14` | `0` → `1` | value returned beside an error |
| `locale/intl.go:150:14` | `0` → `1` | value returned beside an error |
| `locale/intl.go:202:32` | `0` → `1` | offset field not used by these formats |
| `locale/intl.go:230:8` | `<` → `<=` | -0 is 0 |
| `locale/intl.go:230:10` | `0` → `1` | -0 is 0 |
| `locale/names.go:28:19` | `12` → `13` | spare array element |
| `locale/names.go:29:19` | `7` → `8` | spare array element |
| `locale/names.go:31:20` | `8` → `9` | spare array element |
| `locale/names.go:31:23` | `3` → `4` | spare array element |
| `locale/names.go:58:26` | `2` → `3` | spare array element |
| `locale/names.go:58:29` | `3` → `4` | spare array element |
| `locale/names.go:72:11` | `2` → `3` | spare array element |
| `locale/names.go:74:11` | `2` → `3` | spare array element |
| `locale/names.go:76:10` | `2` → `3` | spare array element |
| `locale/names.go:85:31` | `>` → `>=` | the suffix of 10 and 20 is "th" on either branch |
| `locale/names.go:85:44` | `<` → `<=` | the suffix of 10 and 20 is "th" on either branch |
| `locale/names.go:85:46` | `10` → `11` | the suffix of 10 and 20 is "th" on either branch |
| `locale/number.go:149:39` | `0` → `1` | every unit table has the same keys |
| `locale/number.go:314:47` | `1` → `2` | "¤" occurs once |
| `locale/number.go:314:96` | `1` → `2` | "¤" occurs once |
| `locale/parse.go:73:33` | `123456` → `123457` | another probe number yields the same affixes |
| `locale/parse.go:73:42` | `123456` → `123457` | another probe number yields the same affixes |
| `locale/parse.go:74:64` | `1` → `2` | another probe number yields the same affixes |
| `locale/parse.go:83:58` | `<` → `<=` | another probe number yields the same affixes |
| `locale/parse.go:83:60` | `0` → `1` | another probe number yields the same affixes |
| `locale/parse.go:97:15` | `>` → `>=` | the boundary input is refused anyway; affixes of these locales cannot overlap |
| `locale/parse.go:119:92` | `<` → `<=` | the boundary input is refused anyway; affixes of these locales cannot overlap |
| `locale/parse.go:119:107` | `+` → `-` | the boundary input is refused anyway; affixes of these locales cannot overlap |
| `money/amounts.go:104:30` | `1` → `2` | only the sign of the comparison is used |
| `money/amounts.go:110:29` | `1` → `2` | only the sign of the comparison is used |
| `money/interest.go:88:10` | `0` → `1` | value returned beside an error |
| `money/interest.go:92:10` | `0` → `1` | value returned beside an error |
| `money/interest.go:95:10` | `0` → `1` | value returned beside an error |
| `money/interest.go:133:29` | `>` → `>=` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:133:31` | `0` → `1` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:169:10` | `>` → `>=` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:174:13` | `1` → `2` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:175:58` | `10` → `11` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:178:34` | `<` → `<=` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:178:36` | `0` → `1` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:285:47` | `<` → `<=` | at -3 the interest is too little to reach the next half or whole cent, so the shortcut and the exact path round alike |
| `money/interest.go:285:50` | `3` → `4` | one power of ten fewer takes the shortcut, and the exact path gives the same payment |
| `money/interest.go:297:13` | `1` → `2` | more loans take the exact fraction, which is right for any loan |
| `money/interest.go:297:30` | `1` → `2` | more loans take the exact fraction, which is right for any loan |
| `money/interest.go:297:33` | `<=` → `<` | at equality a tie needs a monthly rate with denominator 1, which 60 digits compute exactly |
| `money/interest.go:318:43` | `2` → `3` | the digits grow faster; the rounding is the same |
| `money/interest.go:324:24` | `+` → `-` | payments of about 60 digits are refined further; only payments longer than the precision, which keep its error, differ |
| `money/interest.go:324:32` | `>=` → `>` | a payment of exactly 61 digits is refined further; it is longer than the precision, which keeps its error |
| `money/interest.go:328:40` | `1` → `2` | a wider error bound only takes more digits before the two ends agree |
| `money/interest.go:328:63` | `8` → `9` | a wider error bound only takes more digits before the two ends agree |
| `money/interest.go:328:64` | `-` → `+` | a bound that never lets the ends agree runs to the most digits, which gives the same rounding, only slower |
| `money/interest.go:345:17` | `\|\|` → `&&` | agreeing ends are then not returned early; the most digits give the same rounding |
| `money/interest.go:345:36` | `0` → `1` | the lower end is never above the upper one, so the loop runs to the most digits and rounds the same |
| `money/interest.go:385:41` | `>=` → `>` | assigning an equal value changes nothing |
| `money/interest.go:385:44` | `0` → `1` | assigning an equal value changes nothing |
| `money/interest.go:387:25` | `<` → `<=` | assigning an equal value changes nothing |
| `money/interest.go:387:27` | `0` → `1` | assigning an equal value changes nothing |
| `money/options.go:58:67` | `>=` → `>` | U+0080 has no other case, so it matches no currency either way |
| `money/options.go:68:10` | `0` → `1` | value returned beside an error |
| `money/options.go:71:10` | `0` → `1` | value returned beside an error |
| `money/options.go:76:11` | `0` → `1` | value returned beside an error |
| `money/options.go:79:11` | `0` → `1` | value returned beside an error |
| `money/options.go:85:10` | `0` → `1` | value returned beside an error |
| `money/options.go:88:10` | `0` → `1` | value returned beside an error |
| `money/options.go:108:54` | `1` → `2` | the exact path rounds an amount below a tenth of a cent the same way |
| `money/options.go:109:60` | `10` → `11` | any stand-in between nothing and a half rounds the same way |
| `money/options.go:126:15` | `0` → `1` | value returned beside an error |
| `money/options.go:130:15` | `0` → `1` | value returned beside an error |
| `money/options.go:141:9` | `>=` → `>` | zero takes the same text on either branch |
| `money/options.go:141:12` | `0` → `1` | zero takes the same text on either branch |
| `money/options.go:150:23` | `<` → `<=` | zero takes the same text on either branch |
| `money/options.go:150:25` | `0` → `1` | zero takes the same text on either branch |
| `money/split.go:45:27` | `<` → `<=` | zero has no sign to restore |
| `money/split.go:45:29` | `0` → `1` | zero has no sign to restore |
| `numeric/arithmetic.go:97:12` | `>` → `>=` | a size past the limit implies both factors are non-zero and |times| > 1 |
| `numeric/arithmetic.go:97:27` | `>` → `>=` | a size past the limit implies both factors are non-zero and |times| > 1 |
| `numeric/arithmetic.go:97:29` | `0` → `1` | a size past the limit implies both factors are non-zero and |times| > 1 |
| `numeric/arithmetic.go:115:21` | `-` → `+` | '0' is even, so parity is the same |
| `numeric/arithmetic.go:120:28` | `19` → `20` | capacity or size hint |
| `numeric/arithmetic.go:129:21` | `18` → `19` | one more digit does not move the estimate; bit size 65 acts as 64 |
| `numeric/arithmetic.go:133:52` | `64` → `65` | one more digit does not move the estimate; bit size 65 acts as 64 |
| `numeric/conversion.go:27:10` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:29:10` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:31:10` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:33:10` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:43:10` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:52:11` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:55:11` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:76:10` | `0` → `1` | value returned beside ok=false |
| `numeric/conversion.go:86:10` | `0` → `1` | value returned beside ok=false |
| `numeric/conversion.go:112:17` | `<=` → `<` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/conversion.go:112:20` | `2000` → `2001` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/conversion.go:116:23` | `2` → `3` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/factorial.go:22:10` | `0` → `1` | multiplying by 1 changes nothing |
| `numeric/factorial.go:33:10` | `0` → `1` | value returned beside an error |
| `numeric/factorial.go:44:31` | `1` → `2` | multiplying by 1 changes nothing |
| `numeric/factorial.go:50:10` | `0` → `1` | value returned beside an error |
| `numeric/factorial.go:53:10` | `0` → `1` | value returned beside an error |
| `numeric/fibonacci.go:32:10` | `0` → `1` | value returned beside an error |
| `numeric/fibonacci.go:50:25` | `-` → `+` | extra leading zero bits leave (0, 1) unchanged |
| `numeric/gcd.go:18:19` | `\|\|` → `&&` | 0 divided by a non-zero gcd is 0 |
| `numeric/prime.go:15:23` | `1_000_000` → `1000001` | another exact method or one more witness gives the same verdict |
| `numeric/prime.go:24:25` | `13` → `14` | another exact method or one more witness gives the same verdict |
| `numeric/prime.go:33:16` | `<=` → `<` | the boundary values are composite or not prime on either path |
| `numeric/prime.go:37:32` | `<` → `<=` | the boundary values are composite or not prime on either path |
| `numeric/prime.go:47:29` | `<=` → `<` | the boundary values are composite or not prime on either path |
| `numeric/prime.go:47:34` | `\|\|` → `&&` | the boundary values are composite or not prime on either path |
| `numeric/prime.go:47:39` | `>` → `>=` | the boundary values are composite or not prime on either path |
| `numeric/prime.go:100:14` | `-` → `+` | for a composite, -1 cannot appear after the s-th squaring |
| `numeric/random.go:25:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:34:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:39:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:46:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:75:38` | `<=` → `<` | for a span of exactly 2^32 both paths draw once and give the same value |
| `object/object.go:329:40` | `>` → `>=` | appends nothing, or a size hint |
| `object/object.go:341:37` | `+` → `-` | appends nothing, or a size hint |
| `object/object.go:341:38` | `1` → `2` | capacity or size hint |
| `object/object.go:481:13` | `1` → `2` | any negative value means the work is spent |
| `object/object.go:608:12` | `1` → `2` | any negative value means the work is spent |
| `object/object.go:610:11` | `<` → `<=` | the cost of the map entry, taken next, makes the work negative all the same |
| `object/object.go:610:13` | `0` → `1` | the cost of the map entry, taken next, makes the work negative all the same |
| `object/object.go:627:22` | `<` → `<=` | the cost of the map entry, taken next, makes the work negative all the same |
| `object/object.go:627:24` | `0` → `1` | the cost of the map entry, taken next, makes the work negative all the same |
| `object/object.go:648:13` | `1` → `2` | any negative value means the work is spent |
| `object/object.go:739:14` | `0` → `1` | value returned beside an error |
| `object/object.go:868:12` | `==` → `!=` | a map made here is copied again, which yields the same tree |
| `object/object.go:879:44` | `+` → `-` | capacity or size hint |
| `object/object.go:879:45` | `1` → `2` | capacity or size hint |
| `object/object.go:936:13` | `2` → `3` | the third element is always zero |
| `parallel/parallel.go:113:11` | `0` → `1` | value returned beside ok=false |
| `poll/poll.go:74:38` | `<=` → `<` | a pause is never negative, so the boundary stops either way |
| `poll/poll.go:104:31` | `1` → `2` | capacity or size hint |
| `redact/redact.go:97:45` | `>` → `>=` | empty slices are indistinguishable |
| `retry/retry.go:69:9` | `<` → `<=` | 0 stays 0 |
| `retry/retry.go:69:11` | `0` → `1` | 0 stays 0 |
| `security/filename.go:78:17` | `<` → `<=` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:78:19` | `0` → `1` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:84:12` | `1` → `2` | only the sign of a comparator is used |
| `security/filename.go:114:53` | `>` → `>=` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:114:55` | `0` → `1` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:116:48` | `<` → `<=` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/redirect.go:26:58` | `0x1f` → `32` | a space is already caught |
| `stream/batch.go:32:31` | `1` → `2` | capacity or size hint |
| `stream/batch.go:44:45` | `\|\|` → `&&` | the consumer has already stopped, so no further element is used |
| `stream/map.go:126:67` | `1` → `2` | capacity or size hint |
| `stream/map.go:159:25` | `1` → `2` | -1 and -2 are the same "unknown" sentinel |
| `text/case.go:28:35` | `1` → `2` | the pieces left join to the same string |
| `text/case.go:32:16` | `0` → `1` | the pieces left join to the same string |
| `text/case.go:57:16` | `>` → `>=` | the pieces left join to the same string |
| `text/clean.go:30:19` | `0x1dff` → `7680` | the input is decomposed first, so U+1E00 never appears |
| `text/clean.go:47:12` | `1` → `2` | only the sign of a comparator is used |
| `text/grapheme.go:60:17` | `>=` → `>` | both branches return the same text at the boundary |
| `text/grapheme.go:87:17` | `>=` → `>` | both branches return the same text at the boundary |
| `timezone/timezone.go:150:67` | `0` → `1` | only the date fields are used |
| `timezone/timezone.go:216:23` | `0` → `1` | value returned beside an error |
| `timezone/timezone.go:220:23` | `0` → `1` | value returned beside an error |
| `timezone/timezone.go:225:23` | `0` → `1` | value returned beside an error |
| `timezone/timezone.go:259:14` | `24` → `25` | no zone has two transitions inside the widened window |
| `timezone/timezone.go:286:38` | `2` → `3` | no zone has two transitions inside the widened window |
| `timezone/timezone.go:288:38` | `2` → `3` | no zone has two transitions inside the widened window |
| `timing/debounce.go:107:14` | `++` → `--` | the generation only needs to change |
| `timing/wait.go:49:28` | `1` → `2` | capacity or size hint |
| `validate/validate.go:114:10` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:120:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:124:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:128:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:132:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:149:14` | `>` → `>=` | a doubled digit is never 9; subtracting keeps the same remainder mod 10 |
| `validate/validate.go:153:50` | `+` → `-` | a doubled digit is never 9; subtracting keeps the same remainder mod 10 |
