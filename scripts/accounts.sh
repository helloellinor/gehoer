# The server the app signs in to (`. scripts/accounts.sh`, before a trial's
# GEHOER_DOMAIN is taken away). It adds the address to STAMP, for go
# build's -ldflags. GEHOER_ACCOUNTS says which:
#
#	(unset)	none: the app has no signing in, and no row for it
#	1	the site's own, on GEHOER_DOMAIN
#	http…	that address, for a server on this machine. It ends in
#		/gehoer-lagring/, by which publish-test.sh knows such an app
case "$GEHOER_ACCOUNTS" in
'') ;;
1)
	[ -n "$GEHOER_DOMAIN" ] || {
		echo "GEHOER_ACCOUNTS=1 needs a domain (GEHOER_DOMAIN," \
			".env)." >&2
		exit 1
	}
	A="https://$GEHOER_DOMAIN/gehoer-lagring/"
	STAMP="$STAMP -X main.accountServer=$A"
	;;
http://127.0.0.1:*/gehoer-lagring/ | https://*/gehoer-lagring/)
	STAMP="$STAMP -X main.accountServer=$GEHOER_ACCOUNTS" ;;
*)
	echo "GEHOER_ACCOUNTS is 1, or an address that ends in" \
		"/gehoer-lagring/." >&2
	exit 1
	;;
esac
