# Doomsday Algorithm - Simplified.

A clean implementation of John Conway's Doomsday algorithm for calculating the day of the week for any date between 1600-2099. Benchmarked against Go's time.Weekday() standard library function.

## Future features, hopefully i'll work on.

- Practice / quiz mode
- Calendar visualization
- Benchmark comparison with Zellers congruence and Go time.Weekday().
- Step by step mode

## What makes this implementaiton simpler

Traditional calendar algorithms (like Zeller's congruence) require memorizing complex formulas with multiple modulo operations and cryptic very mathy coefficients. This implementation leverages the elegance of Conway's Doomsday algorithm using just two simple concepts. The same ones that make it easy to calculate the date in your head.

### 1. Anchor days (The "Doomsdays")

Every year has a "doomsday" - a day of the week that certain memorable dates all share. For example, in 2024, the doomsday was Thursday, which means:

- 4/4, 6/6, 8/8, 10/10, 12/12 all fall on Thursday
- 5/9, 9/5, 7/11, 11/7 all fall on Thursday ("I work 9-5 at 7-11" if you wanna rememebr easy)
- Feb 28 (29 if leap year) falls on Thursday
- Jan 3 (4 if leap year) falls on Thursday

In 2025, that day is Friday, 2026 will be Saturday. Easy enough, the tricky part is that there are leap years. Those skip the day by 2. Making is not as "linear" to kind of just go forwards and backwards to figure out this doomsday weekday and then map a given date to that day.

### 2. Simple offset

To find any date's weekday:

1. Find the year's doomsday using the century anchor + year calculation
2. Pick the nearest anchor day in that month
3. Calculate the offset from that anchor day

The first part is basically all the math there is.

## The simplification

This is zelleres congruence, a scary formula. Instead of deciphering this:

```
h = (q + ⌊13(m+1)/5⌋ + K + ⌊K/4⌋ + ⌊J/4⌋ - 2J) mod 7
```

You only need to remember:

- **Century anchors**: 1600s -> 2, 1700s→0, 1800s→5, 1900s→3, 2000s→2
- **Even months**: 4/4, 6/6, 8/8, 10/10, 12/12
- **Odd months**: (5/9, 9/5, 7/11, 11/7)
- **Jan/Feb**: Last day of Feb, and Jan 3/4 depending on leap year

## How it works

The algorithm in `doomsday.CalculateWeekday()` follows these steps:

1. Each century has a base anchor day (0 for 1700s, 5 for 1800s). Find the century anchor.

2. Calculate year's doomsday:

   ```
   doomsday = (century_anchor + year_in_century + (year_in_century ÷ 4)) mod 7
   ```

3. Use the lookup table for memorable dates, find that anchor day in the month.

4. Find how many days away the target date is from the anchor

5. `(doomsday + offset) mod 7`

## Usage

```bash
go run main.go
```

The program will prompt you to enter:

- Year (1700-2099)
- Month (1-12)
- Day (1-31)

And output the day of the week for that date.

## Performance Benchmarking

Quick benchmark with the simple benchmark:

```bash
go run . --benchmark
```

Or use the comprehensive test suite in the `benchmarking/` directory that compares this implementation against Go's standard library `time.Weekday()`:

```bash
cd benchmarking
./run_benchmark.sh
```

### Results

Tested on Apple M2, Go 1.24.4, 100 runs × 1M iterations each:

```
Custom Doomsday:  ~4-10 ns/op
Stdlib Weekday(): ~11-19 ns/op
Speedup:          1.9x - 2.8x faster
```

Example speedups by test case:

- Leap Year Date (2024-02-29): **1.89x faster**
- Y2K (2000-01-01): **2.41x faster**
- Pre-Y2K (1999-12-31): **2.65x faster**
- Bastille Day (1789-07-14): **2.83x faster**
- Moon Landing (1969-07-20): **2.83x faster**

The custom implementation is consistently **2-3x faster** than stdlib while maintaining 100% correctness. The performance gain comes from zero heap allocations, no string conversions, and aggressive inlining.

## Why this approach is cool

It uses memorable dates that are easy to recall and can be done in your head with
practice. The anchor day lookups make the logic look very obvious.

## The math

The Doomsday algorithm works because: The calendar repeats in predictable cycles. Certain dates always share the same weekday within any year and these patterns shift predictably between years and centuries. Also, modulo arithmetic handles the 7-day week cycle really elegantly. At any point during the algorihtm, modding the numbers by 7 can make the mental arithmetic signficiantly easier.

## I did not come up with this, obviously.

Algorithm at its core is invented by John Conway, British mathematician. This is a clean reworking of it cuz I been fascinated with it as of late.
