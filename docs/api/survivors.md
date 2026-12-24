# Surviving mutants

Every mutant that survived the last full run of `internal/tools/mutate`, with the reason no
test catches it. The reasons come from reading the code, one reason per group of sites; they
are not machine-checked.

## Not proven equivalent

| Site | Mutation | What is known |
|---|---|---|
| `decimal/divide.go:201:35` | `17` → `18` | changes only the starting or largest working width; can matter only next to a rounding tie |
| `decimal/divide.go:202:35` | `64` → `65` | changes only the starting or largest working width; can matter only next to a rounding tie |
| `decimal/divide.go:230:48` | `1` → `2` | changes only the starting or largest working width; can matter only next to a rounding tie |
| `decimal/divide.go:312:26` | `0` → `1` | changes only the starting or largest working width; can matter only next to a rounding tie |
| `decimal/divide.go:312:51` | `400` → `401` | changes only the starting or largest working width; can matter only next to a rounding tie |
| `internal/tools/mutate/main.go:36:37` | `1` → `2` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:36:56` | `/` → `*` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:36:57` | `2` → `3` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:5` | `flag.NArg() != 1 \|\| *workers <` → `!(flag.NArg() != 1 \|\| *workers` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:17` | `!=` → `==` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:20` | `1` → `2` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:22` | `\|\|` → `&&` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:34` | `<` → `<=` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:36` | `1` → `2` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:38` | `\|\|` → `&&` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:50` | `<=` → `<` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:38:53` | `0` → `1` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:40:11` | `2` → `3` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:44:32` | `0` → `1` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:47:11` | `!=` → `==` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:49:11` | `2` → `3` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:50:21` | `>` → `>=` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:50:23` | `0` → `1` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:51:11` | `1` → `2` | command wrapper main() has no test (development tool) |
| `internal/tools/mutate/main.go:110:21` | `&&` → `\|\|` | mutant selection or output order in the development tool is not tested |
| `internal/tools/mutate/main.go:171:70` | `-` → `+` | mutant selection or output order in the development tool is not tested |
| `internal/tools/mutate/main.go:184:24` | `\|\|` → `&&` | mutant selection or output order in the development tool is not tested |
| `parallel/parallel.go:127:8` | `++` → `--` | differs only if the parent context is cancelled between the last item and the return |
| `parallel/parallel.go:166:12` | `<` → `<=` | differs only if the parent context is cancelled between the last item and the return |
| `timezone/timezone.go:255:18` | `0` → `1` | no differing instant found in a search of the host zone database |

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
| `csv/csv.go:37:10` | `0` → `1` | value returned beside an error |
| `csv/csv.go:163:11` | `<` → `<=` | 0 has already returned |
| `csv/csv.go:163:13` | `0` → `1` | 0 has already returned |
| `csv/csv.go:164:10` | `0` → `1` | value returned beside an error |
| `csv/csv.go:265:15` | `0` → `1` | value returned beside an error |
| `csv/csv.go:265:121` | `20` → `21` | value returned beside an error |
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
| `date/calendar.go:97:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:101:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:169:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:169:13` | `0` → `1` | value returned beside an error |
| `date/calendar.go:169:16` | `0` → `1` | value returned beside an error |
| `date/calendar.go:181:12` | `7` → `8` | spare array element |
| `date/calendar.go:271:12` | `<` → `<=` | an amount of 0 runs no step |
| `date/calendar.go:271:14` | `0` → `1` | an amount of 0 runs no step |
| `date/calendar.go:276:11` | `>` → `>=` | step is never 0 here |
| `date/calendar.go:306:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:306:13` | `0` → `1` | value returned beside an error |
| `date/calendar.go:309:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:309:13` | `0` → `1` | value returned beside an error |
| `date/calendar.go:320:10` | `0` → `1` | value returned beside an error |
| `date/calendar.go:322:7` | `<=` → `<` | equal days count 0 either way |
| `date/calendar.go:337:52` | `0` → `1` | changes a time-of-day field that the day number or month length ignores |
| `date/duration.go:62:10` | `++` → `--` | the counter or index is only compared with its start value |
| `date/duration.go:64:11` | `++` → `--` | the counter or index is only compared with its start value |
| `date/duration.go:74:72` | `1` → `2` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/duration.go:74:76` | `64` → `65` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/duration.go:87:13` | `++` → `--` | the counter or index is only compared with its start value |
| `date/duration.go:102:11` | `1` → `2` | the counter or index is only compared with its start value |
| `date/duration.go:141:42` | `1` → `2` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/duration.go:143:68` | `1` → `2` | bit size 65 acts as 64; any negative precision means shortest form |
| `date/duration.go:146:7` | `>` → `>=` | the exponent is never 0 in the scientific branch |
| `date/duration.go:146:9` | `0` → `1` | the exponent is never 0 in the scientific branch |
| `date/local.go:32:38` | `48` → `49` | no zone has two transitions inside the widened window |
| `date/local.go:32:77` | `48` → `49` | no zone has two transitions inside the widened window |
| `date/local.go:66:43` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:66:46` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:66:49` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:66:52` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:66:55` | `0` → `1` | only used for a range check whose limit is not at a month end |
| `date/local.go:81:12` | `>` → `>=` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:81:30` | `<` → `<=` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:93:14` | `300_000_000` → `300000001` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:94:14` | `10_000_000` → `10000001` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:109:35` | `/` → `*` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:109:36` | `7` → `8` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:129:37` | `/` → `*` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:129:38` | `12` → `13` | the guard only rejects amounts whose result is out of range anyway |
| `date/local.go:261:44` | `>` → `>=` | sign is only -1 or 1; an exact hit keeps the count |
| `date/local.go:261:80` | `<` → `<=` | sign is only -1 or 1; an exact hit keeps the count |
| `date/local.go:261:82` | `0` → `1` | sign is only -1 or 1; an exact hit keeps the count |
| `date/local.go:393:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:400:11` | `0` → `1` | value returned beside ok=false |
| `date/local.go:414:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:423:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:427:66` | `1` → `2` | bit size 65 acts as 64 |
| `date/local.go:427:70` | `64` → `65` | bit size 65 acts as 64 |
| `date/local.go:454:31` | `1` → `2` | any negative count means all pieces |
| `date/local.go:456:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:469:54` | `1` → `2` | the zone text is the whole suffix, so it occurs once |
| `date/local.go:473:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:484:10` | `0` → `1` | value returned beside ok=false |
| `date/local.go:490:11` | `0` → `1` | value returned beside ok=false |
| `date/local.go:497:11` | `0` → `1` | value returned beside ok=false |
| `date/local.go:516:35` | `0` → `1` | only the date fields of the base instant are replaced |
| `decimal/arithmetic.go:34:9` | `0` → `1` | value returned beside an error |
| `decimal/arithmetic.go:76:20` | `<` → `<=` | a zero sum has already returned |
| `decimal/arithmetic.go:76:22` | `0` → `1` | a zero sum has already returned |
| `decimal/arithmetic.go:118:24` | `<=` → `<` | shortcut boundary: both paths give the same digits |
| `decimal/arithmetic.go:122:18` | `1` → `2` | shortcut boundary: both paths give the same digits |
| `decimal/arithmetic.go:124:10` | `<=` → `<` | shortcut boundary: both paths give the same digits |
| `decimal/arithmetic.go:124:32` | `1` → `2` | shortcut boundary: both paths give the same digits |
| `decimal/decimal.go:65:34` | `1` → `2` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:79:9` | `>=` → `>` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:79:45` | `/` → `*` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:79:48` | `1` → `2` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:79:50` | `<=` → `<` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:94:14` | `1` → `2` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:94:19` | `40` → `41` | fast-path estimate or sentinel: the exact path gives the same result |
| `decimal/decimal.go:149:16` | `\|\|` → `&&` | a shift by zero is the identity |
| `decimal/decimal.go:149:25` | `>=` → `>` | a shift by zero is the identity |
| `decimal/decimal.go:149:28` | `0` → `1` | a shift by zero is the identity |
| `decimal/decimal.go:176:13` | `>` → `>=` | a shift by zero is the identity |
| `decimal/decimal.go:178:13` | `>` → `>=` | a shift by zero is the identity |
| `decimal/decimal.go:188:11` | `<` → `<=` | the equal case is handled earlier or gives the same value |
| `decimal/decimal.go:197:8` | `<` → `<=` | the equal case is handled earlier or gives the same value |
| `decimal/decimal.go:212:13` | `>=` → `>` | the equal case is handled earlier or gives the same value |
| `decimal/decimal.go:212:16` | `0` → `1` | the equal case is handled earlier or gives the same value |
| `decimal/divide.go:42:23` | `1` → `2` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:42:46` | `-` → `+` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:44:11` | `>` → `>=` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:46:18` | `<` → `<=` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:46:20` | `0` → `1` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:57:11` | `1` → `2` | extra guard digits; the sticky remainder keeps rounding exact |
| `decimal/divide.go:125:10` | `<=` → `<` | a drop of 0 removes no digit |
| `decimal/divide.go:173:13` | `<` → `<=` | margin around the size limit; the exact check follows |
| `decimal/divide.go:175:13` | `>=` → `>` | margin around the size limit; the exact check follows |
| `decimal/divide.go:175:27` | `+` → `-` | margin around the size limit; the exact check follows |
| `decimal/divide.go:175:28` | `1` → `2` | margin around the size limit; the exact check follows |
| `decimal/divide.go:175:29` | `+` → `-` | margin around the size limit; the exact check follows |
| `decimal/divide.go:178:168` | `4` → `5` | value returned beside an error |
| `decimal/divide.go:178:169` | `*` → `/` | number inside an error message |
| `decimal/divide.go:196:48` | `<` → `<=` | a difference of exactly 0.5 is not reached by these estimates |
| `decimal/divide.go:209:10` | `0` → `1` | value returned beside an error |
| `decimal/divide.go:216:10` | `0` → `1` | value returned beside an error |
| `decimal/divide.go:249:12` | `<=` → `<` | a drop of 0 removes no digit |
| `decimal/divide.go:249:15` | `0` → `1` | a drop of 0 removes no digit |
| `decimal/gcd.go:43:20` | `0` → `1` | value returned beside an error |
| `decimal/gcd.go:48:21` | `0` → `1` | value returned beside an error |
| `decimal/text.go:48:44` | `1` → `2` | any negative precision means shortest form |
| `decimal/text.go:81:10` | `0` → `1` | value returned beside an error |
| `decimal/text.go:83:10` | `0` → `1` | value returned beside an error |
| `internal/dectext/dectext.go:60:13` | `2000` → `2001` | a float64 is 0 or out of range long before exponent 2000 |
| `internal/dectext/dectext.go:60:23` | `2000` → `2001` | a float64 is 0 or out of range long before exponent 2000 |
| `internal/dectext/dectext.go:61:58` | `64` → `65` | bit size 65 acts as 64 |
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
| `internal/jstimer/jstimer.go:13:7` | `<` → `<=` | 1 ms is returned either way |
| `internal/tools/mutate/main.go:58:19` | `iota` → `(iota) + 1` | outcome values only need to stay distinct |
| `internal/tools/mutate/main.go:200:5` | `err == nil` → `!(err == nil)` | the go command sees the unresolved path too, so the overlay still matches |
| `internal/tools/mutate/main.go:200:9` | `==` → `!=` | the go command sees the unresolved path too, so the overlay still matches |
| `internal/tools/mutate/main.go:286:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:288:57` | `0o600` → `385` | temporary file mode, owner can still read and write |
| `internal/tools/mutate/main.go:288:96` | `0o600` → `385` | temporary file mode, owner can still read and write |
| `internal/tools/mutate/main.go:289:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:296:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:304:10` | `0` → `1` | value returned beside an error |
| `internal/tools/mutate/main.go:312:9` | `0` → `1` | value returned beside an error |
| `internal/uni/grapheme.go:42:8` | `<` → `<=` | the extra pass reads an empty rune and adds 0 bytes |
| `internal/uni/grapheme.go:103:34` | `2` → `3` | a cluster never holds more than two regional indicators |
| `internal/uni/norm.go:97:24` | `<` → `<=` | guarded or empty segment; -1 and -2 are the same sentinel |
| `internal/uni/norm.go:102:10` | `>` → `>=` | guarded or empty segment; -1 and -2 are the same sentinel |
| `internal/uni/norm.go:112:14` | `1` → `2` | guarded or empty segment; -1 and -2 are the same sentinel |
| `internal/uni/norm.go:143:10` | `0` → `1` | value returned beside ok=false |
| `internal/uni/table.go:41:29` | `3` → `4` | the skipped byte of each offset is always zero |
| `internal/uni/word.go:59:9` | `>` → `>=` | at the start of a segment the word status is already false |
| `internal/uni/word.go:65:30` | `>` → `>=` | at the start of a segment the word status is already false |
| `internal/whatwg/host.go:56:51` | `8` → `9` | the input length already bounds the value |
| `internal/whatwg/host.go:85:10` | `0` → `1` | value returned beside ok=false |
| `internal/whatwg/host.go:88:14` | `>` → `>=` | "0" reads as 0 in either radix |
| `internal/whatwg/host.go:95:11` | `0` → `1` | value returned beside ok=false |
| `internal/whatwg/host.go:97:38` | `1` → `2` | any value of 2^32 or more is refused |
| `internal/whatwg/host.go:97:41` | `32` → `33` | any value of 2^32 or more is refused |
| `internal/whatwg/host.go:161:41` | `16` → `17` | the input length already bounds the value |
| `internal/whatwg/host.go:191:16` | `<` → `<=` | the inner loop guards the index; no extra run can be longer |
| `internal/whatwg/host.go:191:18` | `8` → `9` | the inner loop guards the index; no extra run can be longer |
| `internal/whatwg/idna.go:59:11` | `>=` → `>` | a UTF-8 string with non-ASCII text has a lead byte above 0x80 |
| `internal/whatwg/idna.go:81:30` | `0` → `1` | a label starting with a mark or transparent character is refused anyway |
| `internal/whatwg/idna.go:96:8` | `>=` → `>` | a label starting with a mark or transparent character is refused anyway |
| `internal/whatwg/idna.go:96:11` | `0` → `1` | a label starting with a mark or transparent character is refused anyway |
| `internal/whatwg/punycode.go:14:26` | `72` → `73` | the first threshold clamps to the same value |
| `jsonsafe/jsonsafe.go:113:42` | `64` → `65` | bit size 65 acts as 64 |
| `jsonsafe/jsonsafe.go:167:11` | `1` → `2` | only the sign of a comparator is used |
| `jsonsafe/jsonsafe.go:169:10` | `1` → `2` | only the sign of a comparator is used |
| `jsonsafe/jsonsafe.go:171:9` | `0` → `1` | a stable sort treats 0 and 1 alike |
| `limit/bucket.go:51:22` | `0` → `1` | placeholder value, only checked to be finite |
| `limit/bucket.go:53:16` | `0` → `1` | placeholder value, only checked to be finite |
| `limit/bucket.go:134:58` | `>` → `>=` | refilling after zero time adds nothing |
| `limit/bucket.go:134:60` | `0` → `1` | refilling after zero time adds nothing |
| `limit/concurrency.go:38:23` | `0` → `1` | the cost of this waiter is never read |
| `limit/queue.go:25:63` | `1` → `2` | capacity or size hint |
| `limit/rate.go:61:22` | `0` → `1` | the cost of this waiter is never read |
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
| `locale/date.go:123:21` | `1` → `2` | IsInf tests only the sign; any negative precision means shortest form |
| `locale/date.go:126:39` | `1` → `2` | IsInf tests only the sign; any negative precision means shortest form |
| `locale/date.go:128:38` | `1` → `2` | IsInf tests only the sign; any negative precision means shortest form |
| `locale/date.go:196:18` | `\|\|` → `&&` | digits and "_" are written unchanged whether grouped or not |
| `locale/date.go:196:23` | `>=` → `>` | digits and "_" are written unchanged whether grouped or not |
| `locale/date.go:196:35` | `<=` → `<` | digits and "_" are written unchanged whether grouped or not |
| `locale/date.go:225:14` | `&&` → `\|\|` | line breaks are already removed by the first pass; other runs are written unchanged |
| `locale/date.go:240:19` | `4` → `5` | spare array element |
| `locale/date.go:241:19` | `4` → `5` | spare array element |
| `locale/date.go:242:19` | `4` → `5` | spare array element |
| `locale/date.go:252:8` | `<` → `<=` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:252:10` | `0` → `1` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:255:86` | `1` → `2` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:256:76` | `1` → `2` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:307:18` | `>` → `>=` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:307:20` | `1` → `2` | the boundary case is handled earlier or each placeholder occurs once |
| `locale/date.go:445:63` | `64` → `65` | bit size 65 acts as 64 |
| `locale/digits.go:34:10` | `0` → `1` | value returned beside an error |
| `locale/digits.go:80:82` | `1` → `2` | -1 and -2 are the same "absent" sentinel |
| `locale/digits.go:84:83` | `1` → `2` | -1 and -2 are the same "absent" sentinel |
| `locale/digits.go:154:61` | `1` → `2` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:155:39` | `>` → `>=` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:199:14` | `>=` → `>` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:199:17` | `0` → `1` | both sides of the comparison scale alike; a shift by 0 is the identity |
| `locale/digits.go:230:31` | `0` → `1` | value unused by the selected rounding priority or does not affect the magnitude |
| `locale/digits.go:234:39` | `0` → `1` | value unused by the selected rounding priority or does not affect the magnitude |
| `locale/duration.go:39:30` | `<` → `<=` | slicing to the full length changes nothing |
| `locale/duration.go:61:9` | `0` → `1` | value returned beside ok=false |
| `locale/duration.go:84:19` | `<` → `<=` | one extra zero digit of padding |
| `locale/duration.go:90:22` | `<` → `<=` | one extra zero digit of padding |
| `locale/duration.go:106:16` | `<` → `<=` | a total of 1e16 or more is refused anyway |
| `locale/duration.go:115:9` | `>=` → `>` | a total of 1e16 or more is refused anyway |
| `locale/duration.go:115:12` | `16` → `17` | a total of 1e16 or more is refused anyway |
| `locale/duration.go:116:12` | `0` → `1` | value returned beside ok=false |
| `locale/duration.go:120:8` | `<` → `<=` | a total of 1e16 or more is refused anyway |
| `locale/duration.go:120:10` | `16` → `17` | a total of 1e16 or more is refused anyway |
| `locale/duration.go:134:10` | `0` → `1` | value returned beside an error |
| `locale/duration.go:157:10` | `0` → `1` | value returned beside an error |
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
| `locale/names.go:62:11` | `2` → `3` | spare array element |
| `locale/names.go:64:11` | `2` → `3` | spare array element |
| `locale/names.go:66:10` | `2` → `3` | spare array element |
| `locale/names.go:75:31` | `>` → `>=` | the suffix of 10 and 20 is "th" on either branch |
| `locale/names.go:75:44` | `<` → `<=` | the suffix of 10 and 20 is "th" on either branch |
| `locale/names.go:75:46` | `10` → `11` | the suffix of 10 and 20 is "th" on either branch |
| `locale/number.go:149:39` | `0` → `1` | every unit table has the same keys |
| `locale/number.go:304:47` | `1` → `2` | "¤" occurs once |
| `locale/number.go:304:96` | `1` → `2` | "¤" occurs once |
| `locale/parse.go:73:33` | `123456` → `123457` | another probe number yields the same affixes |
| `locale/parse.go:73:42` | `123456` → `123457` | another probe number yields the same affixes |
| `locale/parse.go:74:64` | `1` → `2` | another probe number yields the same affixes |
| `locale/parse.go:83:58` | `<` → `<=` | another probe number yields the same affixes |
| `locale/parse.go:83:60` | `0` → `1` | another probe number yields the same affixes |
| `locale/parse.go:97:15` | `>` → `>=` | the boundary input is refused anyway; affixes of these locales cannot overlap |
| `locale/parse.go:119:92` | `<` → `<=` | the boundary input is refused anyway; affixes of these locales cannot overlap |
| `locale/parse.go:119:107` | `+` → `-` | the boundary input is refused anyway; affixes of these locales cannot overlap |
| `money/amounts.go:78:30` | `1` → `2` | only the sign of the comparison is used |
| `money/amounts.go:83:29` | `1` → `2` | only the sign of the comparison is used |
| `money/interest.go:86:10` | `0` → `1` | value returned beside an error |
| `money/interest.go:90:10` | `0` → `1` | value returned beside an error |
| `money/interest.go:93:10` | `0` → `1` | value returned beside an error |
| `money/interest.go:131:29` | `>` → `>=` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:131:31` | `0` → `1` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:167:10` | `>` → `>=` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:172:13` | `1` → `2` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:173:58` | `10` → `11` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:176:34` | `<` → `<=` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:176:36` | `0` → `1` | the boundary value is over the size limit or rounds the same |
| `money/interest.go:303:41` | `>=` → `>` | assigning an equal value changes nothing |
| `money/interest.go:303:44` | `0` → `1` | assigning an equal value changes nothing |
| `money/interest.go:305:25` | `<` → `<=` | assigning an equal value changes nothing |
| `money/interest.go:305:27` | `0` → `1` | assigning an equal value changes nothing |
| `money/options.go:45:10` | `0` → `1` | value returned beside an error |
| `money/options.go:48:10` | `0` → `1` | value returned beside an error |
| `money/options.go:53:11` | `0` → `1` | value returned beside an error |
| `money/options.go:56:11` | `0` → `1` | value returned beside an error |
| `money/options.go:62:10` | `0` → `1` | value returned beside an error |
| `money/options.go:65:10` | `0` → `1` | value returned beside an error |
| `money/options.go:95:15` | `0` → `1` | value returned beside an error |
| `money/options.go:99:15` | `0` → `1` | value returned beside an error |
| `money/options.go:110:9` | `>=` → `>` | zero takes the same text on either branch |
| `money/options.go:110:12` | `0` → `1` | zero takes the same text on either branch |
| `money/options.go:119:23` | `<` → `<=` | zero takes the same text on either branch |
| `money/options.go:119:25` | `0` → `1` | zero takes the same text on either branch |
| `money/options.go:175:48` | `>` → `>=` | zero takes the same text on either branch |
| `money/split.go:30:27` | `<` → `<=` | zero has no sign to restore |
| `money/split.go:30:29` | `0` → `1` | zero has no sign to restore |
| `money/split.go:62:12` | `0` → `1` | a common scale factor leaves the proportions unchanged |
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
| `numeric/conversion.go:41:10` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:50:11` | `0` → `1` | value returned beside an error |
| `numeric/conversion.go:71:10` | `0` → `1` | value returned beside ok=false |
| `numeric/conversion.go:74:42` | `>=` → `>` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/conversion.go:74:45` | `0` → `1` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/conversion.go:78:10` | `0` → `1` | value returned beside ok=false |
| `numeric/conversion.go:88:10` | `0` → `1` | value returned beside ok=false |
| `numeric/conversion.go:114:17` | `<=` → `<` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/conversion.go:114:20` | `2000` → `2001` | text cannot start with "e"; a different split or threshold computes the same number |
| `numeric/conversion.go:118:23` | `2` → `3` | text cannot start with "e"; a different split or threshold computes the same number |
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
| `numeric/random.go:35:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:40:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:47:10` | `0` → `1` | value returned beside an error |
| `numeric/random.go:76:38` | `<=` → `<` | for a span of exactly 2^32 both paths draw once and give the same value |
| `object/object.go:309:40` | `>` → `>=` | appends nothing, or a size hint |
| `object/object.go:321:37` | `+` → `-` | appends nothing, or a size hint |
| `object/object.go:321:38` | `1` → `2` | capacity or size hint |
| `object/object.go:483:14` | `0` → `1` | value returned beside an error |
| `parallel/parallel.go:113:11` | `0` → `1` | value returned beside ok=false |
| `poll/poll.go:74:38` | `<=` → `<` | a pause is never negative, so the boundary stops either way |
| `poll/poll.go:74:41` | `0` → `1` | a pause is never negative, so the boundary stops either way |
| `poll/poll.go:104:31` | `1` → `2` | capacity or size hint |
| `redact/redact.go:99:45` | `>` → `>=` | empty slices are indistinguishable |
| `redact/redact.go:148:35` | `64` → `65` | bit size 65 acts as 64 |
| `redact/redact.go:151:12` | `>` → `>=` | both branches refuse the same strings |
| `redact/redact.go:151:16` | `&&` → `\|\|` | both branches refuse the same strings |
| `redact/redact.go:155:9` | `0` → `1` | value returned beside ok=false |
| `retry/backoff.go:62:42` | `0` → `1` | the raw delay is never -Inf |
| `retry/retry.go:69:9` | `<` → `<=` | 0 stays 0 |
| `retry/retry.go:69:11` | `0` → `1` | 0 stays 0 |
| `security/filename.go:80:17` | `<` → `<=` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:80:19` | `0` → `1` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:86:12` | `1` → `2` | only the sign of a comparator is used |
| `security/filename.go:116:53` | `>` → `>=` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:116:55` | `0` → `1` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/filename.go:118:48` | `<` → `<=` | 0 was replaced by the default, a leading dot was trimmed, or the stem is empty |
| `security/redirect.go:26:58` | `0x1f` → `32` | a space is already caught |
| `stream/batch.go:32:31` | `1` → `2` | capacity or size hint |
| `stream/batch.go:44:45` | `\|\|` → `&&` | the consumer has already stopped, so no further element is used |
| `stream/map.go:126:67` | `1` → `2` | capacity or size hint |
| `stream/map.go:159:25` | `1` → `2` | -1 and -2 are the same "unknown" sentinel |
| `text/case.go:22:33` | `1` → `2` | the pieces left join to the same string |
| `text/case.go:26:16` | `0` → `1` | the pieces left join to the same string |
| `text/case.go:51:16` | `>` → `>=` | the pieces left join to the same string |
| `text/clean.go:30:19` | `0x1dff` → `7680` | the input is decomposed first, so U+1E00 never appears |
| `text/clean.go:47:12` | `1` → `2` | only the sign of a comparator is used |
| `text/grapheme.go:60:17` | `>=` → `>` | both branches return the same text at the boundary |
| `text/grapheme.go:87:17` | `>=` → `>` | both branches return the same text at the boundary |
| `timezone/timezone.go:150:67` | `0` → `1` | only the date fields are used |
| `timezone/timezone.go:201:23` | `0` → `1` | value returned beside an error |
| `timezone/timezone.go:205:23` | `0` → `1` | value returned beside an error |
| `timezone/timezone.go:210:23` | `0` → `1` | value returned beside an error |
| `timezone/timezone.go:244:14` | `24` → `25` | no zone has two transitions inside the widened window |
| `timezone/timezone.go:271:38` | `2` → `3` | no zone has two transitions inside the widened window |
| `timezone/timezone.go:273:38` | `2` → `3` | no zone has two transitions inside the widened window |
| `timing/debounce.go:96:14` | `++` → `--` | the generation only needs to change |
| `timing/wait.go:49:28` | `1` → `2` | capacity or size hint |
| `validate/validate.go:81:10` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:87:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:91:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:95:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:99:12` | `0` → `1` | value returned beside ok=false |
| `validate/validate.go:119:14` | `>` → `>=` | a doubled digit is never 9; subtracting keeps the same remainder mod 10 |
| `validate/validate.go:123:39` | `+` → `-` | a doubled digit is never 9; subtracting keeps the same remainder mod 10 |
