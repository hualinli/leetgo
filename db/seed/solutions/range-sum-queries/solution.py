import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, q = data[0], data[1]
    pref = [0] * (n + 1)
    for i in range(n):
        pref[i + 1] = pref[i] + data[2 + i]
    out = []
    idx = 2 + n
    for _ in range(q):
        l, r = data[idx], data[idx + 1]
        out.append(str(pref[r + 1] - pref[l]))
        idx += 2
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
