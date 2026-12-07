function minimum(package) {
	if (package ~ /databasetest$|testsupport$|\/cmd\/|\/seed$/) return 0
	if (package ~ /\/internal\/domain$/) return 95
	if (package ~ /\/internal\/application\//) return 90
	if (package ~ /\/internal\/(infrastructure|platform)\/|\/internal\/app$/) return 80
	return 0
}

NR == 1 { next }

{
	split($1, location, ":")
	file = location[1]
	package = file
	sub(/\/[^\/]+$/, "", package)
	key = file ":" location[2]
	statements = $2
	if (!(key in seen)) {
		seen[key] = 1
		total[package] += statements
	}
	if ($3 > 0 && !(key in hit)) {
		hit[key] = 1
		covered[package] += statements
	}
}

END {
	count = 0
	for (package in total) names[++count] = package
	n = count
	for (i = 2; i <= n; i++) {
		value = names[i]
		for (j = i - 1; j >= 1 && names[j] > value; j--) names[j + 1] = names[j]
		names[j + 1] = value
	}
	for (i = 1; i <= n; i++) {
		package = names[i]
		percent = total[package] ? 100 * covered[package] / total[package] : 100
		required = minimum(package)
		if (percent < required) failed = 1
		printf "%-4s %6.1f%%  min %3d%%  %s\n", (percent < required) ? "FAIL" : "ok", percent, required, package
	}
	exit failed
}
