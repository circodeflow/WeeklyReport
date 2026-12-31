# Cross-package tests emit the same block once per test binary. Count it
# once, covered if any binary executed it. Compare before rounding.
BEGIN {
    split("WeeklyReport common controller middleware model router service", required, " ")
}
NR == 1 {
    if ($0 != "mode: atomic") invalid = 1
    next
}
{
    if (NF != 3 || $1 !~ /\.go:[0-9]+\.[0-9]+,[0-9]+\.[0-9]+$/ ||
        $2 !~ /^[0-9]+$/ || $3 !~ /^[0-9]+$/ ||
        ($1 in statements && statements[$1] != $2)) invalid = 1
    statements[$1] = $2
    if ($3 > 0) hit[$1] = 1
}
function report(name, count, size, minimum) {
    if (!size) {
        print name ": 缺少覆盖率数据"
        failed = 1
        return
    }
    below = count * 100 < minimum * size
    printf "%-14s %5d / %-5d %6.2f%%  %s\n", name, count, size, count*100/size, below ? "低于 " minimum "%" : ""
    if (below) failed = 1
}
END {
    if (invalid || NR < 2) {
        print "覆盖率文件格式无效"
        exit 1
    }
    for (block in statements) {
        packageName = block
        sub(/\/[^/]+$/, "", packageName)
        sub(/^github[.]com\/circodeflow\/WeeklyReport\//, "", packageName)
        if (packageName == "github.com/circodeflow/WeeklyReport") packageName = "WeeklyReport"
        n = statements[block]
        sizes[packageName] += n
        covered[packageName] += n * hit[block]
        total += n
        executed += n * hit[block]
    }
    for (i in required) sizes[required[i]] += 0
    for (pkg in sizes)
        report(pkg, covered[pkg], sizes[pkg], pkg == "WeeklyReport" ? 0 : 80)
    report("total", executed, total, 85)
    if (enforce && failed) exit 1
}
