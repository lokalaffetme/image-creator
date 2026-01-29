package render

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"internal-image-generator/internal/config"
	"internal-image-generator/internal/logging"
	"internal-image-generator/internal/metrics"
	"net/url"
	"path/filepath"
	"time"

	"github.com/chromedp/chromedp"
)

type ImageRenderer struct {
	BrowserContext     context.Context
	ConcurrencyLimiter chan struct{}
}

type Storage interface {
	Persist(data []byte, filename string) error
	GenerateURL(filename string) string
}

func (renderer *ImageRenderer) Process(storage Storage, templateID string, templateDir string,
	data map[string]interface{}, width, height int) (string, error) {
	htmlContent, err := renderer.createHTML(templateID, templateDir, data)
	if err != nil {
		logging.ApplicationLogger.Errorw("HTML rendering failed",
			"template", templateID,
			"directory", templateDir,
			"error", err,
		)
		return "", fmt.Errorf("template rendering failed: %w", err)
	}

	metrics.Metrics.ImagesGeneratedTotal.WithLabelValues(templateID).Inc()

	imageData, err := renderer.captureImage(renderer.BrowserContext, templateID, htmlContent, width, height)
	if err != nil {
		logging.ApplicationLogger.Errorw("Screenshot generation failed",
			"template", templateID,
			"error", err,
		)
		return "", fmt.Errorf("image capture failed: %w", err)
	}

	filename := createFilename(templateID)
	if err = storage.Persist(imageData, filename); err != nil {
		logging.ApplicationLogger.Errorw("Image storage failed",
			"template", templateID,
			"filename", filename,
			"error", err,
		)
		return "", fmt.Errorf("image storage failed: %w", err)
	}

	return storage.GenerateURL(filename), nil
}

func (renderer *ImageRenderer) createHTML(templateID string, templateDir string,
	values map[string]interface{}) (string, error) {

	templatePath := filepath.Join(config.GetTemplates().Dir, templateDir, templateID+".html")
	parsedTemplate, parseErr := template.ParseFiles(templatePath)
	if parseErr != nil {
		return "", parseErr
	}

	var contentBuffer bytes.Buffer
	executionErr := parsedTemplate.Execute(&contentBuffer, values)
	if executionErr != nil {
		return "", executionErr
	}

	return contentBuffer.String(), nil
}

func (renderer *ImageRenderer) captureImage(ctx context.Context, templateID string,
	htmlContent string, width, height int) ([]byte, error) {

	var screenshot []byte
	_, timeoutCancel := context.WithTimeout(ctx, 10*time.Second)
	defer timeoutCancel()

	tabContext, tabCancel := chromedp.NewContext(ctx)
	metrics.Metrics.ActiveTabs.WithLabelValues(templateID).Inc()
	defer func() {
		metrics.Metrics.ActiveTabs.WithLabelValues(templateID).Dec()
		tabCancel()
	}()

	encodedHTML := "data:text/html," + url.PathEscape(htmlContent)
	browserActions := chromedp.Tasks{
		chromedp.EmulateViewport(int64(width), int64(height)),
		chromedp.Navigate(encodedHTML),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Evaluate(`
			document.body.style.margin='0'; 
			document.body.style.padding='0'; 
			document.documentElement.style.margin='0'; 
			document.documentElement.style.padding='0';
		`, nil),
		chromedp.CaptureScreenshot(&screenshot),
	}

	startTime := time.Now()
	executionErr := chromedp.Run(tabContext, browserActions...)
	if executionErr != nil {
		return nil, fmt.Errorf("browser execution failed: %w", executionErr)
	}

	metrics.Metrics.ImageGenDuration.WithLabelValues(templateID).Observe(time.Since(startTime).Seconds())
	return screenshot, nil
}
func createFilename(templateID string) string {
	timeStamp := time.Now().Format("2006-01-02_15-04-05")
	return fmt.Sprintf("%s_%s.png", templateID, timeStamp)
}
