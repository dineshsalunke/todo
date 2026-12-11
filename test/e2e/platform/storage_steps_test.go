//go:build e2e

package platform_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

const (
	valkeyKey    = "e2e-key"
	valkeyValue  = "e2e-value"
	objectKey    = "e2e-object.txt"
	objectBody   = "e2e-object-body"
	accessKeyKey = "access-key"
	secretKeyKey = "secret-key"
	mediaSecret  = "s3-media"
	backupSecret = "s3-backups"
	adminSecret  = "s3-admin"
)

type s3Credentials struct {
	secret string
}

func (w *world) registerStorage(sc *godog.ScenarioContext) {
	sc.Given(`^Valkey is running$`, w.valkeyIsRunning)
	sc.Given(`^the media bucket exists$`, w.mediaBucketExists)
	sc.When(`^Operator stores a value in Valkey$`, w.storeValkeyValue)
	sc.When(`^Operator stores an object in the media bucket$`, w.storeMediaObject)
	sc.When(`^Operator lists the buckets$`, w.listBuckets)
	sc.Then(`^Operator gets the same value back$`, w.valkeyReturnsValue)
	sc.Then(`^Operator gets the same object back$`, w.mediaReturnsObject)
	sc.Then(`^Operator sees a separate backup bucket$`, w.backupBucketIsListed)
	sc.Then(`^the backup bucket has its own credentials$`, w.backupBucketIsPrivate)
}

func (w *world) valkeyPod(ctx context.Context) (string, error) {
	out, err := w.kube.inNamespace(ctx, "", "get", "pod", "-l", valkeyLabel, "-o", "jsonpath={.items[0].metadata.name}")
	if err != nil || out == "" {
		return "", fmt.Errorf("expected a Valkey pod, got %q: %w", out, err)
	}
	return "pod/" + out, nil
}

func (w *world) valkeyIsRunning(ctx context.Context) error {
	pod, err := w.valkeyPod(ctx)
	if err != nil {
		return err
	}
	return w.kube.waitFor(ctx, pod, "condition=Ready")
}

func (w *world) storeValkeyValue(ctx context.Context) error {
	pod, err := w.valkeyPod(ctx)
	if err != nil {
		return err
	}
	_, err = w.execIn(ctx, pod, "valkey-cli", "SET", valkeyKey, valkeyValue)
	return err
}

func (w *world) valkeyReturnsValue(ctx context.Context) error {
	pod, err := w.valkeyPod(ctx)
	if err != nil {
		return err
	}
	out, err := w.execIn(ctx, pod, "valkey-cli", "GET", valkeyKey)
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != valkeyValue {
		return fmt.Errorf("expected %q, got %q", valkeyValue, out)
	}
	return nil
}

func (w *world) mediaBucketExists(ctx context.Context) error {
	out, err := w.s3(ctx, s3Credentials{secret: mediaSecret}, "s3api", "head-bucket", "--bucket", mediaBucket)
	if err != nil {
		return fmt.Errorf("expected bucket %s to exist, got %q: %w", mediaBucket, out, err)
	}
	return nil
}

func (w *world) storeMediaObject(ctx context.Context) error {
	_, err := w.s3(ctx, s3Credentials{secret: mediaSecret},
		"s3", "cp", "-", "s3://"+mediaBucket+"/"+objectKey)
	return err
}

func (w *world) mediaReturnsObject(ctx context.Context) error {
	out, err := w.s3(ctx, s3Credentials{secret: mediaSecret}, "s3", "cp", "s3://"+mediaBucket+"/"+objectKey, "-")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != objectBody {
		return fmt.Errorf("expected %q, got %q", objectBody, out)
	}
	return nil
}

func (w *world) listBuckets(ctx context.Context) error {
	w.output, w.err = w.s3(ctx, s3Credentials{secret: adminSecret}, "s3", "ls")
	return nil
}

func (w *world) backupBucketIsListed() error {
	if w.err != nil {
		return w.err
	}
	if !strings.Contains(w.output, backupBucket) || !strings.Contains(w.output, mediaBucket) {
		return fmt.Errorf("expected buckets %s and %s, got %q", mediaBucket, backupBucket, w.output)
	}
	return nil
}

func (w *world) backupBucketIsPrivate(ctx context.Context) error {
	mediaKey, err := w.secretValue(ctx, mediaSecret, accessKeyKey)
	if err != nil {
		return err
	}
	backupKey, err := w.secretValue(ctx, backupSecret, accessKeyKey)
	if err != nil {
		return err
	}
	if mediaKey == backupKey {
		return fmt.Errorf("expected different access keys for %s and %s, got the same", mediaSecret, backupSecret)
	}
	if _, err := w.s3(ctx, s3Credentials{secret: mediaSecret}, "s3api", "head-bucket", "--bucket", backupBucket); err == nil {
		return fmt.Errorf("expected media credentials to be refused on bucket %s, got access", backupBucket)
	}
	return nil
}

func (w *world) s3(ctx context.Context, creds s3Credentials, args ...string) (string, error) {
	accessKey, err := w.secretValue(ctx, creds.secret, accessKeyKey)
	if err != nil {
		return "", err
	}
	secretKey, err := w.secretValue(ctx, creds.secret, secretKeyKey)
	if err != nil {
		return "", err
	}
	w.podSeq++
	name := fmt.Sprintf("e2e-aws-%d", w.podSeq)
	command := []string{
		"run", name, "--rm", "-i", "--quiet", "--restart=Never", "--image=" + imageAWS,
		"--labels=e2e=true," + nameLabel + "=media",
		"--env=AWS_ACCESS_KEY_ID=" + accessKey, "--env=AWS_SECRET_ACCESS_KEY=" + secretKey,
		"--env=AWS_DEFAULT_REGION=us-east-1", "--env=AWS_EC2_METADATA_DISABLED=true",
		"--", "--endpoint-url", s3Endpoint,
	}
	return w.kube.inNamespace(ctx, objectBody, append(command, args...)...)
}
