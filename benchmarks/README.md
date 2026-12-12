# Benchmarks
The following are the benchmarks for the Go implementations of solutions for each day. The results are as measured by a `BenchmarkMain` benchmark in each solution.

## CPU time

 &nbsp;  | 2015 | 2016 | 2017 | 2018 | 2019 | 2020 | 2021 | 2022 | 2023 | 2024 | 2025 | 2026
 ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---: 
Day 1 | 50.4µs | 49.8µs | 15.8µs | 7.86ms | 16.1µs | 285µs | 7.75µs | 7.28µs | 568µs | 43µs | 57µs | 15.9µs
Day 2 | 147µs | 104µs | 30.6µs | 32ms | 213ms | 1.39ms | 967ns | 2.38µs | 23.1µs | 50.2µs | **🔴 39.6ms** | 683ns
Day 3 | 739µs | 177µs | 2ns | 14.3ms | 54.6ms | 39.5µs | 21.7µs | 14.1µs | 2.15ms | 16.4µs | 214µs | 4.4ms
Day 4 | 1.02s | 7.93ms | 642µs | 323µs | 10.1ms | 413µs | 393µs | 10.1µs | 63.1µs | 269µs | 1.41ms | 99.4µs
Day 5 | 840µs | 7.72s | 50.9ms | 75ms | 129µs | 16.5µs | 692µs | 6.71µs | 35.5µs | 21.6µs | 86.5µs | 233µs
Day 6 | 1.52s | 64.5µs | 4.59ms | 14.6ms | 704µs | 605µs | 709ns | 16.1µs | 3.43ms | 52.8ms | 58.6µs | 46.1µs
Day 7 | 9.69ms | 2.74ms | 1.2ms | 1.24ms | 34.6ms | 496µs | 32µs | 4.87µs | 323µs | 15.4ms | 10.7µs | 111µs
Day 8 | 104µs | 64.9µs | 1.17ms | 433µs | 92.2µs | 797µs | 272µs | 186µs | 1.57ms | 9.5µs | 3.35ms | 426ns
Day 9 | 10ms | 2.13ms | 48.9µs | 271ms | 45.9ms | 482µs | 112µs | 198µs | 108µs | 1.33ms | **🔴 31.5ms** | 2.5ms
Day 10 | 114ms | 1.8ms | 157µs | 202ms | 10.4ms | 55.4µs | 27.8µs | 441ns | 2.67ms | 95.9µs | 2.79ms | **🔴 24.4ms**
Day 11 | 25.6ms | **🔴 20.2s** | 299µs | 838ms | 11.8ms | 9.8ms | 262µs | 3.5ms | 264µs | 385ns | 179µs | **🔴 16.9ms**
Day 12 | 1.4ms | 308ms | 8.38ms | - | 442ms | 42.3µs | 2.75ms | 894µs | 37.3ms | 787µs | 53.4µs | 7.23ms
Day 13 | 176ms | 155µs | 437ms | 2.38ms | **🔴 3.37s** | 16.1µs | 87µs | 1.38ms | 1.88ms | 53.7µs | - | -
Day 14 | 1.61ms | **🔴 9.24s** | 183ms | - | 3.76ms | 2.6ms | 181µs | 3.69ms | 29.7ms | 276µs | - | -
Day 15 | 3.77s | 17.1µs | 441ms | - | 974ms | **🔴 272ms** | **🔴 189ms** | 1.01µs | 148µs | 560µs | - | -
Day 16 | 853µs | 72.7ms | 5.39ms | - | 224ms | 3.53ms | 23.6µs | **🔴 895ms** | 5.13ms | 3.14ms | - | -
Day 17 | 25ms | 22.3ms | 184ms | 16.1ms | 17.2ms | 9.53ms | 312µs | 688µs | **🔴 166ms** | 1.13µs | - | -
Day 18 | 340ms | 175ms | 7.92ms | 173ms | 1.37s | 1.24ms | 15.5ms | 476µs | 27.2µs | 10.2ms | - | -
Day 19 | 929ms | 85.9ms | 1.15ms | 50.9µs | 1.58s | 8.95ms | 33.7ms | 413ms | 237µs | 17.9µs | - | -
Day 20 | 2.61s | 205µs | 13ms | 901µs | 560ms | **🔴 415ms** | 8.89ms | 315ms | 22.2ms | 29.2µs | - | -
Day 21 | 14.6µs | 182ms | 221ms | **🔴 26.4s** | 66.4ms | 424µs | 3.37ms | 268µs | 9.89ms | 17.8ms | - | -
Day 22 | 508ms | 1.52s | 368ms | 764ms | - | 164ms | 8.38ms | **🔴 506ms** | 8.94ms | **🔴 58ms** | - | -
Day 23 | 45.9µs | 2.74ms | 1.79ms | 4.53ms | 1s | 169ms | **🔴 83.4ms** | 60.3ms | **🔴 189ms** | **🔴 121ms** | - | -
Day 24 | **🔴 24.3s** | 90.9ms | 283ms | 59.2ms | 152ms | 47.4ms | 545µs | 89.2ms | 928µs | 75.9µs | - | -
Day 25 | 68.3ms | 206ms | 210ms | 20.4ms | **🔴 4.3s** | 70.4µs | 37.6ms | 1.87µs | - | 384µs | - | -
*Total* | *35.4s* | *39.9s* | *2.42s* | *28.9s* | *14.5s* | *1.11s* | *386ms* | *2.29s* | *482ms* | *282ms* | *79.4ms* | *55.9ms*

## Heap memory

 &nbsp;  | 2015 | 2016 | 2017 | 2018 | 2019 | 2020 | 2021 | 2022 | 2023 | 2024 | 2025 | 2026
 ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---:  | ---: 
Day 1 | 17.0 KB | 108 KB | 4.9 KB | 9.5 MB | 3.5 KB | 12.9 KB | None | None | None | None | None | None
Day 2 | 276 KB | 12.6 KB | 15.2 KB | 17.2 MB | 235 MB | 556 KB | None | None | None | None | None | None
Day 3 | 456 KB | 488 KB | None | 57.3 MB | 94.3 MB | 55.0 KB | 24.6 KB | None | 3.0 MB | None | None | None
Day 4 | 455 MB | 11.3 MB | 514 KB | 379 KB | 244 KB | 480 KB | 516 KB | None | None | None | None | None
Day 5 | 1.4 MB | 3.8 GB | 57.0 KB | 129 MB | 211 KB | 9.8 KB | 2.1 MB | None | 40.2 KB | None | None | None
Day 6 | 214 MB | 32.0 KB | 1.7 MB | 12.0 KB | 1.3 MB | 511 KB | None | None | 112 B | None | None | None
Day 7 | 10.8 MB | 3.3 MB | 897 KB | 128 KB | 57.1 MB | 649 KB | 53.3 KB | None | 70.4 KB | None | None | None
Day 8 | 61.6 KB | 163 KB | 235 KB | 1.2 MB | 104 KB | 1.0 MB | 107 KB | None | 10.3 KB | None | 246 KB | None
Day 9 | 10.1 MB | 163 KB | 22.1 KB | 383 MB | 46.4 MB | 184 KB | 251 KB | 492 KB | 326 KB | None | None | 1.8 MB
Day 10 | 185 MB | 4.2 MB | 1.8 KB | **🔴 1.6 GB** | 19.1 MB | 21.7 KB | 14.3 KB | None | 894 KB | None | **🔴 3.8 MB** | **🔴 16.0 MB**
Day 11 | 7.9 MB | **🔴 22.9 GB** | 442 KB | 1.6 MB | 2.5 MB | 1.6 MB | 1.1 KB | None | 75.8 KB | None | 180 KB | **🔴 22.7 MB**
Day 12 | 728 KB | 12.8 KB | 2.8 MB | - | 215 MB | 20.0 KB | 6.5 MB | None | **🔴 94.8 MB** | None | None | 227 KB
Day 13 | 114 MB | 178 KB | 7.6 KB | 2.5 MB | **🔴 14.3 GB** | 5.7 KB | 29.4 KB | 651 KB | 1.3 MB | None | - | -
Day 14 | 1.2 MB | 2.7 GB | 27.7 MB | - | 327 KB | 2.5 MB | 98.1 KB | 410 KB | 83.5 KB | None | - | -
Day 15 | **🔴 2.9 GB** | 5.7 KB | 5.0 B | - | 1.3 GB | 240 MB | **🔴 105 MB** | None | 17.9 KB | None | - | -
Day 16 | 766 KB | 222 MB | 3.9 MB | - | 481 MB | 1.6 MB | 26.7 KB | 39.1 MB | 44.5 MB | 328 KB | - | -
Day 17 | 2.3 KB | 24.1 MB | 32.3 KB | 8.5 MB | 24.4 MB | 8.8 MB | 144 B | 688 KB | **🔴 81.3 MB** | None | - | -
Day 18 | 279 MB | 44.8 MB | 14.9 MB | 142 MB | 892 MB | 1.6 MB | 1.9 MB | None | None | None | - | -
Day 19 | 420 MB | 48.2 MB | 1.7 MB | 13.7 KB | 2.2 GB | 6.9 MB | 3.3 MB | 86.9 MB | 248 KB | None | - | -
Day 20 | **🔴 2.4 GB** | 343 KB | 19.9 MB | 910 KB | 553 MB | **🔴 1.4 GB** | **🔴 67.1 MB** | None | 29.6 KB | None | - | -
Day 21 | None | 188 MB | **🔴 298 MB** | 604 KB | 60.6 MB | 412 KB | 2.1 MB | 131 KB | 8.2 MB | 436 KB | - | -
Day 22 | 466 MB | 5.3 GB | 7.2 MB | 334 MB | - | 153 MB | 866 KB | **🔴 7.7 GB** | 434 KB | **🔴 2.1 GB** | - | -
Day 23 | 13.8 KB | 4.0 MB | 2.1 MB | 9.0 MB | 800 MB | 8.0 MB | 16.6 MB | None | 8.7 MB | 148 MB | - | -
Day 24 | 22.1 MB | 33.7 MB | **🔴 1.0 GB** | 193 MB | 165 MB | 50.8 MB | 152 KB | 4.2 MB | 128 KB | 680 KB | - | -
Day 25 | 1.0 B | 296 MB | 377 KB | 1.4 MB | 39.4 MB | 149 KB | 21.4 MB | None | - | None | - | -
*Total* | *7.5 GB* | *35.6 GB* | *1.4 GB* | *2.9 GB* | *21.4 GB* | *1.9 GB* | *228 MB* | *7.8 GB* | *244 MB* | *2.3 GB* | *4.2 MB* | *40.7 MB*