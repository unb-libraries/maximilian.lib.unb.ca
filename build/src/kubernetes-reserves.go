package main

const reservesUri = "reserves.lib.unb.ca"

// reservesSiteUrls maps the namespaces reserves runs in to the site's base URL,
// passed as --uri so links don't depend on the pod's DEFAULT_URI.
var reservesSiteUrls = map[string]string{
	"dev":  "https://dev-reserves.lib.unb.ca",
	"prod": "https://reserves.lib.unb.ca",
}

func executeReservesUli(podNamespace string, user string, ref string, campus string) (string, string) {
	return runInPod(reservesUri, podNamespace, []string{
		// as the php-fpm user, so the console never leaves root-owned cache files;
		// runuser execs php directly, unlike su -c, which goes through a shell
		"runuser", "-u", "nginx", "--",
		"php", "/app/html/bin/console", "reserves:login-link", user,
		"--ref=" + ref,
		"--campus=" + campus,
		"--uri=" + reservesSiteUrls[podNamespace],
		"--no-interaction",
	})
}
