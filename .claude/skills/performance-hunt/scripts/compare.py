"""Evaluate independent paired measurements against a preselected improvement floor."""
import argparse
import csv
import json
import math
import statistics

def evaluate(pairs, direction, floor):
    n = len(pairs)
    if n < 12:
        raise ValueError("Provide at least 12 independent pairs")
    if direction not in ("lower", "higher") or not math.isfinite(floor):
        raise ValueError("Invalid direction or floor")
    if any(not math.isfinite(x) or x <= 0 for pair in pairs for x in pair):
        raise ValueError("Measurements must be finite and positive")
    sign = 1 if direction == "higher" else -1
    gains = sorted(sign * ((b - a) / a) * 100 for a, b in pairs)
    if not all(map(math.isfinite, gains)):
        raise ValueError("Invalid ratio")
    # Largest trimmed rank with binomial tail <= 2.5% on either side.
    tail = 0
    for k in range(n // 2 + 1):
        tail += math.comb(n, k)
        if 40 * tail > 2**n:
            break
    k -= 1  # The loop stops one rank past the last acceptable tail.
    low, high = gains[k], gains[n-1-k]
    return dict(pairs=n, before=statistics.median(a for a,b in pairs),
                after=statistics.median(b for a,b in pairs),
                median_gain_pct=statistics.median(gains),
                median_interval_pct=[low, high], floor_pct=floor,
                verdict="pass" if low >= floor else "fail" if high < floor else "inconclusive")

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("csv_path")
    parser.add_argument("--direction", choices=["higher","lower"], required=True)
    parser.add_argument("--floor", type=float, required=True)
    args = parser.parse_args()
    try:
        with open(args.csv_path, newline="", encoding="utf-8") as stream:
            rows = csv.reader(stream)
            if next(rows, None) != ["before","after"]:
                raise ValueError("Expected before,after header")
            pairs = [(float(a),float(b)) for a,b in rows]
        result = evaluate(pairs, args.direction, args.floor)
    except (ValueError, OSError, csv.Error) as error:
        parser.error(str(error))
    print(json.dumps(result, allow_nan=False))
    raise SystemExit(0 if result["verdict"] == "pass" else 1)

if __name__ == "__main__":
    main()
