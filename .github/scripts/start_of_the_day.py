"""PandoraOS: the start screen picture in README.md and README.en.md, by the date.

At Christmas, New Year, Easter, Halloween, the 4th of July and Thanksgiving the
one with that day's greeting (docs/media/start-<day>.gif, the same days as on
the VRX and the website's docs/season.js), otherwise the normal one. Changes the
READMEs only when the picture changes; .github/workflows/start-of-the-day.yml
runs it each night and commits the change.
"""
import datetime
import os
import re
import sys

NORMAL = "docs/media/startbildschirm.png"


def easter(y):
    a, b, c = y % 19, y // 100, y % 100
    d, e, f = b // 4, b % 4, (b + 8) // 25
    g = (b - f + 1) // 3
    h = (19 * a + b - d - g + 15) % 30
    i, k = c // 4, c % 4
    l = (32 + 2 * e + 2 * i - h - k) % 7
    m = (a + 11 * h + 22 * l) // 451
    n = h + l - 7 * m + 114
    return datetime.date(y, n // 31, n % 31 + 1)


def thanksgiving(y):
    first = datetime.date(y, 11, 1)
    return first + datetime.timedelta(days=(3 - first.weekday()) % 7 + 21)   # weekday(): Thursday is 3


def season(day):
    y, md = day.year, day.month * 100 + day.day
    if 1201 <= md <= 1226:
        return "christmas"
    if md >= 1227:
        return f"newyear-{y + 1}"
    if md <= 106:
        return f"newyear-{y}"
    if -13 <= (day - easter(y)).days <= 1:
        return "easter"
    if 1017 <= md <= 1101:
        return "halloween"
    if 630 <= md <= 706:
        return "july4"
    if -6 <= (day - thanksgiving(y)).days <= 3:
        return "thanksgiving"
    return ""


def main():
    day = datetime.date.fromisoformat(sys.argv[1]) if len(sys.argv) > 1 else datetime.date.today()
    s = season(day)
    pic = f"docs/media/start-{s}.gif" if s else NORMAL
    if not os.path.exists(pic):   # a year not made yet: the normal one
        pic = NORMAL
    changed = False
    for readme, alt in (("README.md", "Startbildschirm"), ("README.en.md", "Start screen")):
        text = open(readme, encoding="utf-8").read()
        new = re.sub(r"^!\[" + alt + r"\]\(docs/media/[^)\s]+\)$", f"![{alt}]({pic})", text, count=1, flags=re.M)
        if new != text:
            open(readme, "w", encoding="utf-8", newline="").write(new)
            changed = True
    print(f"{day}: {s or 'normal'} -> {pic}" + ("" if changed else " (unchanged)"))


if __name__ == "__main__":
    main()
