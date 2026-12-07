function minimum(package) {
	if (package ~ /databasetest$|testsupport$|\/cmd\//) return 0
	if (package ~ /\/internal\/domain$/) return 95
	if (package ~ /\/internal\/application\//) return 90
	if (package ~ /\/internal\/(infrastructure|platform)\/|\/internal\/app$/) return 80
	return 0
}

/coverage:/ {
	package = ($1 == "ok") ? $2 : $1
	match($0, /[0-9.]+% of statements/)
	percent = substr($0, RSTART, RLENGTH) + 0
	required = minimum(package)
	if (percent < required) failed = 1
	printf "%-4s %6.1f%%  min %3d%%  %s\n", (percent < required) ? "FAIL" : "ok", percent, required, package
	next
}

/^(FAIL|---)/ { failed = 1 }

{ print }

END { exit failed }
