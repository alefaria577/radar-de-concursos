//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// OCR de editais escaneados (PDF que é só imagem), usando o reconhecimento de texto que já vem no
// Windows 10/11 (Windows.Data.Pdf + Windows.Media.Ocr). Grátis, sem internet e sem IA.

const scriptOCR = `param([string]$pdf, [int]$max = 40)
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$metodos = [System.WindowsRuntimeSystemExtensions].GetMethods()
$asTaskOp = ($metodos | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1' })[0]
$asTaskAc = ($metodos | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction' })[0]
function Esperar($op, [Type]$tipo) { $t = $asTaskOp.MakeGenericMethod($tipo).Invoke($null, @($op)); $t.Wait(-1) | Out-Null; return $t.Result }
function EsperarAcao($ac) { $t = $asTaskAc.Invoke($null, @($ac)); $t.Wait(-1) | Out-Null }
[Windows.Storage.StorageFile, Windows.Storage, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Pdf.PdfDocument, Windows.Data.Pdf, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Pdf.PdfPageRenderOptions, Windows.Data.Pdf, ContentType = WindowsRuntime] | Out-Null
[Windows.Media.Ocr.OcrEngine, Windows.Foundation, ContentType = WindowsRuntime] | Out-Null
[Windows.Globalization.Language, Windows.Globalization, ContentType = WindowsRuntime] | Out-Null
[Windows.Graphics.Imaging.BitmapDecoder, Windows.Graphics, ContentType = WindowsRuntime] | Out-Null
[Windows.Storage.Streams.InMemoryRandomAccessStream, Windows.Storage.Streams, ContentType = WindowsRuntime] | Out-Null
$arq = Esperar ([Windows.Storage.StorageFile]::GetFileFromPathAsync($pdf)) ([Windows.Storage.StorageFile])
$doc = Esperar ([Windows.Data.Pdf.PdfDocument]::LoadFromFileAsync($arq)) ([Windows.Data.Pdf.PdfDocument])
$motor = $null
try { $motor = [Windows.Media.Ocr.OcrEngine]::TryCreateFromLanguage([Windows.Globalization.Language]::new('pt-BR')) } catch {}
if ($motor -eq $null) { $motor = [Windows.Media.Ocr.OcrEngine]::TryCreateFromUserProfileLanguages() }
if ($motor -eq $null) { [Console]::Error.WriteLine('OCR_INDISPONIVEL'); exit 3 }
$n = [Math]::Min([int]$doc.PageCount, $max)
for ($i = 0; $i -lt $n; $i++) {
  $pag = $doc.GetPage([uint32]$i)
  $fluxo = [Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
  $opc = [Windows.Data.Pdf.PdfPageRenderOptions]::new()
  $opc.DestinationWidth = [uint32]1800
  EsperarAcao ($pag.RenderToStreamAsync($fluxo, $opc))
  $dec = Esperar ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($fluxo)) ([Windows.Graphics.Imaging.BitmapDecoder])
  $bmp = Esperar ($dec.GetSoftwareBitmapAsync([Windows.Graphics.Imaging.BitmapPixelFormat]::Bgra8, [Windows.Graphics.Imaging.BitmapAlphaMode]::Premultiplied)) ([Windows.Graphics.Imaging.SoftwareBitmap])
  $res = Esperar ($motor.RecognizeAsync($bmp)) ([Windows.Media.Ocr.OcrResult])
  foreach ($linha in $res.Lines) { [Console]::Out.WriteLine($linha.Text) }
  [Console]::Out.WriteLine('')
  $pag.Dispose()
}
`

// ocrPDF lê o texto de um PDF escaneado. Leva de alguns segundos a ~1 minuto (até 40 páginas).
func ocrPDF(dados []byte) (string, error) {
	pasta := filepath.Join(pastaCache, "ocr")
	os.MkdirAll(pasta, 0755)
	script := filepath.Join(pasta, "ocr.ps1")
	// BOM UTF-8 para o PowerShell 5 ler os acentos do script
	if err := os.WriteFile(script, append([]byte{0xEF, 0xBB, 0xBF}, []byte(scriptOCR)...), 0644); err != nil {
		return "", err
	}
	arq := filepath.Join(pasta, fmt.Sprintf("edital-%d.pdf", time.Now().UnixNano()))
	if err := os.WriteFile(arq, dados, 0644); err != nil {
		return "", err
	}
	defer os.Remove(arq)
	ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script, "-pdf", arq)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	var errBuf strings.Builder
	cmd.Stderr = &errBuf
	out, err := cmd.Output()
	if strings.Contains(errBuf.String(), "OCR_INDISPONIVEL") {
		return "", fmt.Errorf("o reconhecimento de texto do Windows não está instalado (Configurações > Hora e idioma > Idioma > Português > Opções > Reconhecimento óptico de caracteres)")
	}
	if err != nil && len(out) == 0 {
		e := strings.TrimSpace(errBuf.String())
		if len(e) > 300 {
			e = e[:300]
		}
		return "", fmt.Errorf("OCR do Windows falhou: %v %s", err, e)
	}
	return string(out), nil
}
