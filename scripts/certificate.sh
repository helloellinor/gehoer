# What the Mac app is signed with (`. scripts/certificate.sh`, from the
# repository's root): it sets SIGN, for codesign, or stops.
#
# The app keeps its key to the player's account in the keychain, and only
# an app signed with the same certificate may read it there. An ad hoc
# build let out by mistake signs everyone on a Mac out. So without the
# certificate nothing is built, unless GEHOER_AD_HOC=1 asks for it: such an
# app has no signing in, and is not for others (docs/ACCOUNTS.md).
if [ -n "$GEHOER_AD_HOC" ]; then
	[ -z "$GEHOER_ACCOUNTS" ] || {
		echo "An ad hoc build (GEHOER_AD_HOC) can't sign in" \
			"(GEHOER_ACCOUNTS): leave out one of them." >&2
		exit 1
	}
	SIGN=-
else
	SIGN=$(cat packaging/certificate.sha1)
	security find-identity -p codesigning | grep -q "$SIGN" || {
		echo "Gehør's certificate is not in this Mac's keychain," \
			"so the app is not built." >&2
		echo "It is \"Gehør app signing\", $SIGN." >&2
		echo "What to do: docs/ACCOUNTS.md, «The certificate»." >&2
		echo "For a build only for this Mac, without signing in:" \
			"GEHOER_AD_HOC=1 $0" >&2
		exit 1
	}
fi
