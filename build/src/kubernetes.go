package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	v1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	corev1client "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
	"os"
	"strings"
)

func getK8sConfig() *rest.Config {
	kubeconfig := os.Getenv("HOME") + "/.kube/config"
	if _, err := os.Stat(kubeconfig); errors.Is(err, os.ErrNotExist) {
		return getInClusterConfig()
	} else {
		return getFileKubeConfig(kubeconfig)
	}
}

func getK8sClient(config *rest.Config) corev1client.CoreV1Interface {
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}

	return clientset.CoreV1()
}

func getFileKubeConfig(kubeconfig string) *rest.Config {
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		panic(err.Error())
	}
	return config
}

func getInClusterConfig() *rest.Config {
	config, err := rest.InClusterConfig()
	if err != nil {
		panic(err.Error())
	}
	return config
}

func getPodNameFromUri(client corev1client.CoreV1Interface, podUri string, podNamespace string) (string, string) {
	labelSelector := fmt.Sprintf("app.kubernetes.io/instance=%s", strings.ReplaceAll(podUri, ".", "-"))

	listOptions := metaV1.ListOptions{
		LabelSelector: labelSelector,
		Limit:         1,
	}
	pods, err := client.Pods(podNamespace).List(context.TODO(), listOptions)

	if err != nil {
		panic(err.Error())
	}

	for _, pod := range pods.Items {
		return pod.GetName(), ""
	}

	labelSelector = fmt.Sprintf("uri=%s", podUri)
	listOptions = metaV1.ListOptions{
		LabelSelector: labelSelector,
		Limit:         1,
	}
	pods, err = client.Pods(podNamespace).List(context.TODO(), listOptions)

	if err != nil {
		panic(err.Error())
	}

	for _, pod := range pods.Items {
		return pod.GetName(), ""
	}

	return "", fmt.Sprintf("Error! No pods exist matching [uri=%s, namespace=%s]", podUri, podNamespace)
}

// executeRemotePodCommand runs command in the pod's default container. command
// is an argv list run directly, not through a shell, so arguments that came from
// Slack can't inject shell syntax. Returns stdout and stderr; err is set if the
// exec failed or the command exited non-zero.
func executeRemotePodCommand(client corev1client.CoreV1Interface, config *rest.Config, podName string, podNamespace string, command []string) (string, string, error) {
	buf := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	request := client.RESTClient().
		Post().
		Namespace(podNamespace).
		Resource("pods").
		Name(podName).
		SubResource("exec").
		VersionedParams(&v1.PodExecOptions{
			Command: command,
			Stdin:   false,
			Stdout:  true,
			Stderr:  true,
			TTY:     false,
		}, scheme.ParameterCodec)
	exec, err := remotecommand.NewSPDYExecutor(config, "POST", request.URL())
	if err != nil {
		return "", "", fmt.Errorf("%w creating executor for %v/%v", err, podNamespace, podName)
	}
	err = exec.StreamWithContext(context.TODO(), remotecommand.StreamOptions{
		Stdout: buf,
		Stderr: errBuf,
	})
	if err != nil {
		return buf.String(), errBuf.String(), fmt.Errorf("%w running %s on %v/%v", err, command[0], podNamespace, podName)
	}

	return buf.String(), errBuf.String(), nil
}

// runInPod finds the pod for podUri in podNamespace and runs command there,
// returning trimmed stdout, or a message fit to show in Slack.
func runInPod(podUri string, podNamespace string, command []string) (string, string) {
	config := getK8sConfig()
	client := getK8sClient(config)
	podName, errorMsg := getPodNameFromUri(client, podUri, podNamespace)
	if errorMsg != "" {
		return "", errorMsg
	}
	output, errOutput, err := executeRemotePodCommand(client, config, podName, podNamespace, command)
	if err != nil {
		fmt.Println(err)
		fmt.Println(errOutput)
		detail := strings.TrimSpace(errOutput)
		if detail == "" {
			detail = strings.TrimSpace(output)
		}
		return "", fmt.Sprintf("Error! %s failed on %s/%s:\n%s", command[0], podNamespace, podName, formatSlackCode(detail))
	}
	return strings.TrimSpace(output), ""
}
