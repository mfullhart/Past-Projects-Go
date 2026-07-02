# Analysis 10: Grand Finale

## Algorithms Length & Runtime Table

| Graph | 2opt Path Length | 2opt Time (ms) | Held-Karp Path Length | Held-Karp Time (s) | Branch Path Length | Branch Time (s) |
|-------|------------------|----------------|-----------------------|--------------------|--------------------|-----------------|
| 3     | 115              | 0              | 115                   | 0                  | 115                | 0               |
| 4     | 188              | 0              | 188                   | 0                  | 188                | 0               |
| 5     | 241              | 0              | 241                   | 0                  | 241                | 0.001           |
| 6     | 209              | 0              | 209                   | 0                  | 209                | 0.001           |
| 7     | 300              | 0              | 300                   | 0.001              | 300                | 0.007           |
| 8     | 237              | 0              | 237                   | 0.001              | 237                | 0.052           |
| 9     | 247              | 0              | 247                   | 0.002              | 247                | 0.167           |
| 10    | 281              | 0              | 281                   | 0.005              | 281                | 3.673           |
| 11    | 370              | 0              | 333                   | 0.01               | 333                | 5.73            |
| 12    | 272              | 1              | 272                   | 0.025              | 272                | 2m 15.377       |
| 13    | 332              | 1              | 332                   | 0.062              | 332                | 3m 2.74         |
| 14    | 286              | 1              | 286                   | 0.15               | 286                | 6m 51.449       |
| 15    | 392              | 1              | 356                   | 0.4                | Ran 60+ Min        |                 |
| 16    | 333              | 1              | 333                   | 0.933              |                    |                 |
| 17    | 380              | 1              | 380                   | 2.238              |                    |                 |
| 18    | 377              | 1              | 377                   | 5.198              |                    |                 |
| 19    | 362              | 2              | 430                   | 12.77              |                    |                 |
| 20    | 473              | 2              | 454                   | 29.093             |                    |                 |
| 21    | 377              | 2              | 377                   | 1m 5.431           |                    |                 |
| 22    | 361              | 2              | 361                   | 2m 35.911          |                    |                 |
| 23    | 471              | 1              | 428                   | 6m 6.42            |                    |                 |
| 24    | 439              | 3              | Ran Out of Memory     |                    |                    |                 |
| 25    | 457              | 3              |                       |                    |                    |                 |
| 26    | 459              | 2              |                       |                    |                    |                 |
| 27    | 467              | 3              |                       |                    |                    |                 |
| 28    | 503              | 6              |                       |                    |                    |                 |
| 29    | 495              | 6              |                       |                    |                    |                 |
| 30    | 505              | 4              |                       |                    |                    |                 |
| 31    | 504              | 6              |                       |                    |                    |                 |
| 32    | 505              | 4              |                       |                    |                    |                 |
| 33    | 484              | 6              |                       |                    |                    |                 |
| 34    | 576              | 6              |                       |                    |                    |                 |
| 35    | 538              | 6              |                       |                    |                    |                 |
| 36    | 546              | 11             |                       |                    |                    |                 |
| 37    | 594              | 9              |                       |                    |                    |                 |
| 38    | 509              | 12             |                       |                    |                    |                 |
| 39    | 641              | 11             |                       |                    |                    |                 |
| 40    | 598              | 16             |                       |                    |                    |                 |

The tests compared three different approaches for solving the Traveling Salesman Problem from small to large maps. 
The 2-opt method proved to be the fastest, handling even 40-city maps in milliseconds, though it sometimes missed the
absolute shortest route. Held-Karp consistently found perfect solutions and worked efficiently up to 23 cities,
but couldn't handle larger maps due to running out of memory. The Branch & Bound method, while accurate, became 
impractically slow after 14 cities. These results show a clear trade-off: for small maps (under 15 cities), Held-Karp 
delivers perfect routes quickly; for medium maps (15-23 cities), it's worth trying Held-Karp if your system can support
it; and for larger maps, 2-opt becomes the only viable option, though you'll sacrifice some route optimization. 
For real-world applications, the choice depends on whether you prioritize speed or accuracy.

These results were a little bit different than what I expected. I was expecting 2opt to be more consistently optimal 
early on, but graph 11 showed that it was not (370 vs 333). Held-Karp was also faster than branch in terms of the graphs
that both could run, which I assumed it would be the opposite, but that also is dependent on how optimized my code is 
and if good heuristics are used. I also assumed branch would make it through at least a few more graphs, but it became
a little impractical in terms of runtime and overhead.