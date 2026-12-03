package main

func executeDrupalUli(podUri string, podNamespace string, userUid string) (string, string) {
	return runInPod(podUri, podNamespace, []string{"/scripts/drupalUli.sh", userUid})
}
