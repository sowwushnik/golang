## Checkpoint – week 4 practice, 29.12.2026

Meirkhan, SE-2506. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 6, ~ 0, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: How many since last time? – 3/3 tests in 14:26.
- Warm-up from memory: 9 of 9 right from memory.
- Checker: 10 of 10 requirements passed; 1091 parallel requests sent, 1091 counted.
- Recall: 6 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result | Note                                                                 |
| --- | --------------------------- | ------ | -------------------------------------------------------------------- |
| 1   | starts with -race, 405, 404 | Passed | 405 and 404                                                          |
| 2   | 400 and 404, both counted   | Passed | 400 and 404                                                          |
| 3   | load generator, no race     | Passed | Requests sent:  1000 /stats reports: 1003 (keys: 1000, uptime: 102s) |
| 4   | Ctrl+C under load           | Passed | [worker] stopped  Shutting down... Stopped.                          |

- The place, or “none found”: none found
- Why it is too long – or why every line there needs the lock: In internal/store/store.go, every lock (RLock/Lock) only guards direct map access (Get, Set, Delete) or copying s.data into a new map (Snapshot). Slow work such as JSON encoding (json.NewEncoder(w).Encode), HTTP I/O, and worker logging all happen outside the lock after RUnlock()/Unlock() returns.

#### Requirements sweep

| ID  | Requirement                                                                  | Result | Note |
| --- | ---------------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400       | OK     | –    |
| H2  | GET /data returns all pairs as one JSON object                               | OK     | –    |
| H3  | GET /data/{key}: 200 or 404                                                  | OK     | –    |
| H4  | DELETE /data/{key}: 200 or 404                                               | OK     | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                                   | OK     | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404              | OK     | –    |
| C1  | The store is protected by a mutex                                            | OK     | –    |
| C2  | The request counter is protected                                             | OK     | –    |
| C3  | Every request is counted, also 400, 404 and 405                              | OK     | –    |
| C4  | go run -race . reports nothing under load; the README says how it was tested | OK     | –    |
| W1  | Prints requests and keys every 5 seconds with a time.Ticker                  | OK     | –    |
| W2  | Stops on a signal, the loop uses select                                      | OK     | –    |
| W3  | Stops the ticker and reports; main waits for it                              | OK     | –    |
| D1  | main catches SIGINT and SIGTERM                                              | OK     | –    |
| D2  | Shutdown with a timeout; running requests finish                             | OK     | –    |
| D3  | http.ErrServerClosed is not an error; final message, exit code 0             | OK     | –    |
| G1  | Store[K comparable, V any] with Set, Get, Delete, Snapshot (a copy)          | OK     | –    |
| G2  | The server uses Store[string, string]                                        | OK     | –    |

### Checker (check.go)

| ID  | Requirement                                                            | Result | Note |
| --- | ---------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400 | Passed | –    |
| H2  | GET /data returns all pairs as one JSON object                         | Passed | –    |
| H3  | GET /data/{key}: 200 or 404                                            | Passed | –    |
| H4  | DELETE /data/{key}: 200 or 404                                         | Passed | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                             | Passed | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404        | Passed | –    |
| C1  | The store is protected by a mutex                                      | Passed | –    |
| C2  | The request counter is protected                                       | Passed | –    |
| C3  | Every request is counted, also 400, 404 and 405                        | Passed | –    |
| D2  | Shutdown with a timeout; running requests finish                       | Passed | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                     | Req. | Topic                        | Result | My prediction or written answer                                                                                                                       | Did what A2 asks |
| ------------------------ | ---- | ---------------------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Twelve seconds           | W1   | Channels, select, context    | ✓      | [worker] requests=3 keys=3                                                                                                                            | –                |
| Why a copy?              | G1   | Mutex, atomic, races         | ✓      | In Go, a map is a reference type. Returning s.data only returns a header pointing to the exact same hash table in memory—it does not freeze the data. | –                |
| A number as a value      | H1   | HTTP: routes, statuses, JSON | ✓      | Status: 400 Bad Request Body: a JSON error object (e.g., {"error":"invalid JSON"} or whatever message your handler writes on decode failure).         | –                |
| A slice as a key         | G2   | Generics                     | ✓      | []string does not satisfy comparable                                                                                                                  | –                |
| Forget one return        | H3   | HTTP: routes, statuses, JSON | ✓      | {"error":"not found"} {"key":"missing","value":""}                                                                                                    | –                |
| Two readers, two seconds | C1   | Mutex, atomic, races         | ✓      | Both requests will take ~2 seconds—the second one will NOT wait for the first one (total time will be ~2s, not ~4s).                                  | –                |

### Bug forecast – on my own

| Bug                      | My forecast                                                                                                                                                          | What I saw                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Result |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Nobody says “done”       | The server will hang forever during graceful shutdown                                                                                                                | After removing defer close(done) (or defer wg.Done()) from the worker, I ran go run . and pressed Ctrl+C. The server started normally and handled requests, and when I pressed Ctrl+C, the HTTP server shut down and the worker printed its stopped message (if it logs one) and returned from the loop. However, the program never exited—the terminal hung indefinitely because main stayed blocked forever waiting on <-done (or wg.Wait()). I had to force-kill it to get the prompt back.                                                                                                                 | ✓      |
| The original, not a copy | a fatal runtime crash                                                                                                                                                | After changing Snapshot() to return s.data directly (while keeping s.mu.RLock() and defer s.mu.RUnlock()), I ran the server with go run -race . and then ran go run check.go -only load. The race detector immediately printed WARNING: DATA RACE showing a concurrent read/iteration of the map (in the GET /data JSON encoder or the background worker) racing with a write to s.data (in Set or Delete), because RUnlock() had already executed when Snapshot() returned. Under the concurrent load test, the server also risked crashing with fatal error: concurrent map iteration and map write.         | ✓      |
| Five of what?            | The shutdown timeout becomes 5 nanoseconds instead of 5 seconds, so srv.Shutdown(ctx) will time out immediately instead of waiting for in-flight requests to finish. | After changing 5*time.Second to time.Duration(5) in context.WithTimeout(...) in main.go, I ran the server with go run . and executed go run check.go -only stop. Because time.Duration is measured in nanoseconds, time.Duration(5) gave the server only 5 nanoseconds to shut down instead of 5 seconds. As soon as shutdown was triggered, srv.Shutdown(ctx) immediately timed out with context deadline exceeded and exited without waiting for in-flight requests to finish cleanly (causing the -only stop check to report that the server failed to shut down gracefully / dropped the running request). | ✓      |

### Recall – my code from memory

| Question                                                                         | My answer                                                                       | Result |
| -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------ |
| The exact name and type of your request counter, and the line that increases it. | requests atomic.Int64 — s.requests.Add(1)                                       | ✓      |
| Which of your store methods use RLock, which use Lock?                           | RLock: Get, Snapshot; Lock: Set, Delete                                         | ✓      |
| Write the case that stops your worker, word for word.                            | case <-ctx.Done(): return                                                       | ✓      |
| The line in main that waits for the worker.                                      | <-done                                                                          | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second) | ✓      |
| The full signature of your Get method, with the receiver.                        | func (s *Store[K, V]) Get(key K) (V, bool)                                      | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
