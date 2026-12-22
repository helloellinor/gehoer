# The baked pictures (assets/baked) of this folder, for the scripts that
# build with them (`. scripts/baked.sh`, from the repository's root).
#
# bake-assets.sh empties assets/baked and fills it again over some
# minutes, and another session may be at that in the same folder. So it
# leaves a mark, build/.baking with its pid, from its start until the
# pictures are whole; a bake cut off leaves its mark behind. Only this
# folder's mark is looked at: a bake in another folder has nothing to do
# with the pictures here.
BAKING=build/.baking
BAKE="\"$(pwd -P)/scripts/bake-assets.sh\""

# baking gives the pid of the bake at work in this folder, or fails. The
# pid must still be a bake's: a pid is used again when its owner is gone.
# Where ps may not run (in a sandbox), a pid alive is taken for a bake.
baking() {
	P=$(cat "$BAKING" 2>/dev/null) && [ -n "$P" ] &&
		kill -0 "$P" 2>/dev/null || return 1
	case "$(ps -ww -o command= -p "$P" 2>/dev/null)" in
	*bake-assets.sh* | '') echo "$P" ;;
	*) return 1 ;;
	esac
}

# bake_begins marks this folder as being baked, or stops when it is
# already. The mark is made whole, then linked: only one can win.
bake_begins() {
	mkdir -p build
	echo $$ > "$BAKING.$$"
	# there already, but its bake is gone: cut off, so taken over
	ln "$BAKING.$$" "$BAKING" 2>/dev/null || P=$(baking) ||
		mv -f "$BAKING.$$" "$BAKING"
	rm -f "$BAKING.$$"
	if [ "$(cat "$BAKING")" != $$ ]; then
		echo "The pictures here are already being baked" \
			"(pid ${P:-?}). When that is done, run: $BAKE" >&2
		return 1
	fi
}

# bake_done takes the mark away: the pictures are whole.
bake_done() { rm -f "$BAKING"; }

# baked_whole waits while this folder is being baked, and fails, with
# what to run, when there is no whole set of pictures. A set made before
# there was a mark is known by its size: a hundred or more.
baked_whole() {
	TOLD=
	while P=$(baking); do
		[ -n "$TOLD" ] ||
			echo "Waiting: the pictures here are being baked" \
				"(pid $P)." >&2
		TOLD=1
		sleep 2
	done
	[ -f "$BAKING" ] ||
		[ "$(ls assets/baked 2>/dev/null | wc -l)" -lt 100 ] ||
		return 0
	echo "No whole set of baked pictures here. Run: $BAKE" >&2
	return 1
}

# baked_copy <folder> puts a copy of the pictures there, taken whole, so
# a bake that begins later in the build does not reach it.
baked_copy() {
	while :; do
		baked_whole || return 1
		rm -rf "$1"
		COPIED=
		cp -R assets/baked "$1" 2>/dev/null && COPIED=1
		# a bake that began while it was copied: once more
		[ ! -f "$BAKING" ] || continue
		[ -z "$COPIED" ] || return 0
		echo "Could not copy assets/baked to $1. To see why, run:" \
			"cp -R \"$(pwd -P)/assets/baked\" \"$(pwd -P)/$1\"" >&2
		return 1
	done
}
