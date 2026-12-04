package client

import (
	"bytes"
	"fmt"
	"html/template"
	"subtrack/internal/domain"
)

type verificationView struct {
	Name       string
	Code       string
	TTLMinutes int
}

type reminderView struct {
	Name   string
	Amount string
	Date   string
}

var (
	verificationHTMLTmpl = template.Must(template.New("verify").Parse(`<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
</head>
<body style="margin:0;padding:0;background:#f6f7fb;
  font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Arial,sans-serif;color:#172038;">
  <div style="display:none;max-height:0;overflow:hidden;opacity:0;">
    Код подтверждения Subtrack: {{.Code}} (действует {{.TTLMinutes}} мин).
  </div>
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
    style="background:#f6f7fb;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
          style="max-width:520px;background:#ffffff;border:1px solid #e1e5ef;
          border-radius:16px;overflow:hidden;">
          <tr>
            <td style="padding:26px 28px 18px;border-bottom:1px solid #e1e5ef;">
              <table role="presentation" cellpadding="0" cellspacing="0">
                <tr>
                  <td style="width:32px;height:32px;border-radius:9px;background:#315bef;
                    color:#ffffff;font-weight:700;font-size:17px;text-align:center;
                    vertical-align:middle;">S</td>
                  <td style="padding-left:10px;font-size:18px;font-weight:700;
                    letter-spacing:-0.03em;color:#172038;">subtrack</td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:28px;">
              <span style="display:inline-block;padding:5px 11px;border-radius:999px;
                background:#edf1ff;color:#315bef;font-size:12px;font-weight:600;
                margin-bottom:14px;">Подтверждение почты</span>
              <h1 style="margin:0 0 10px;font-size:22px;line-height:1.25;
                letter-spacing:-0.03em;color:#172038;">Здравствуйте, {{.Name}}!</h1>
              <p style="margin:0 0 22px;font-size:15px;line-height:1.55;color:#667289;">
                Введите этот код в окне авторизации, чтобы подтвердить адрес электронной
                почты и завершить вход в Subtrack.
              </p>
              <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
                style="background:#edf1ff;border:1px solid #cdd8ff;border-radius:12px;
                margin-bottom:22px;">
                <tr>
                  <td align="center" style="padding:20px 16px;
                    font-family:'SFMono-Regular',Consolas,'Liberation Mono',monospace;
                    font-size:32px;font-weight:700;letter-spacing:8px;
                    color:#224de0;">{{.Code}}</td>
                </tr>
              </table>
              <p style="margin:0;font-size:13px;line-height:1.55;color:#7c879b;">
                Код действует {{.TTLMinutes}} минут. Если вы не запрашивали подтверждение,
                просто проигнорируйте это письмо.
              </p>
            </td>
          </tr>
          <tr>
            <td style="padding:16px 28px;background:#f7f8fc;
              border-top:1px solid #e1e5ef;font-size:12px;color:#7c879b;">
              Subtrack · Учёт подписок и напоминания о списаниях
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))

	reminderHTMLTmpl = template.Must(template.New("reminder").Parse(`<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
</head>
<body style="margin:0;padding:0;background:#f6f7fb;
  font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Arial,sans-serif;color:#172038;">
  <div style="display:none;max-height:0;overflow:hidden;opacity:0;">
    {{.Name}}: списание {{.Amount}} ₽ запланировано на {{.Date}}.
  </div>
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
    style="background:#f6f7fb;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
          style="max-width:520px;background:#ffffff;border:1px solid #e1e5ef;
          border-radius:16px;overflow:hidden;">
          <tr>
            <td style="padding:26px 28px 18px;border-bottom:1px solid #e1e5ef;">
              <table role="presentation" cellpadding="0" cellspacing="0">
                <tr>
                  <td style="width:32px;height:32px;border-radius:9px;background:#315bef;
                    color:#ffffff;font-weight:700;font-size:17px;text-align:center;
                    vertical-align:middle;">S</td>
                  <td style="padding-left:10px;font-size:18px;font-weight:700;
                    letter-spacing:-0.03em;color:#172038;">subtrack</td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:28px;">
              <span style="display:inline-block;padding:5px 11px;border-radius:999px;
                background:#edf1ff;color:#315bef;font-size:12px;font-weight:600;
                margin-bottom:14px;">Напоминание о списании</span>
              <h1 style="margin:0 0 10px;font-size:22px;line-height:1.25;
                letter-spacing:-0.03em;color:#172038;">Скоро оплата подписки</h1>
              <p style="margin:0 0 20px;font-size:15px;line-height:1.55;color:#667289;">
                Проверьте баланс карты или отмените автопродление заранее,
                если сервис больше не нужен.
              </p>
              <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
                style="background:#f7f8fc;border:1px solid #e1e5ef;border-radius:12px;
                margin-bottom:20px;">
                <tr>
                  <td style="padding:16px 18px;">
                    <table role="presentation" width="100%" cellpadding="0" cellspacing="0"
                      style="font-size:14px;">
                      <tr>
                        <td style="padding:5px 0;color:#667289;">Сервис</td>
                        <td align="right" style="padding:5px 0;font-weight:600;
                          color:#172038;">{{.Name}}</td>
                      </tr>
                      <tr>
                        <td style="padding:5px 0;color:#667289;">Сумма</td>
                        <td align="right" style="padding:5px 0;font-weight:700;
                          font-size:16px;color:#315bef;">{{.Amount}} ₽</td>
                      </tr>
                      <tr>
                        <td style="padding:5px 0;color:#667289;">Дата списания</td>
                        <td align="right" style="padding:5px 0;font-weight:600;
                          color:#172038;">{{.Date}}</td>
                      </tr>
                    </table>
                  </td>
                </tr>
              </table>
              <p style="margin:0;font-size:13px;line-height:1.55;color:#7c879b;">
                Вы получили это письмо, потому что в настройках профиля Subtrack
                включены email-напоминания.
              </p>
            </td>
          </tr>
          <tr>
            <td style="padding:16px 28px;background:#f7f8fc;
              border-top:1px solid #e1e5ef;font-size:12px;color:#7c879b;">
              Subtrack · Учёт подписок в рублях
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))
)

func renderVerificationEmail(name, code string, ttlMinutes int) (subject, textBody, htmlBody string, err error) {
	subject = "Код подтверждения Subtrack: " + code
	textBody = fmt.Sprintf(
		"Здравствуйте, %s!\n\nВаш код подтверждения Subtrack: %s\nКод действует %d минут.\n\n"+
			"Если вы не запрашивали код, проигнорируйте это письмо.",
		name, code, ttlMinutes,
	)
	var buf bytes.Buffer
	if err = verificationHTMLTmpl.Execute(&buf, verificationView{
		Name: name, Code: code, TTLMinutes: ttlMinutes,
	}); err != nil {
		return "", "", "", err
	}
	return subject, textBody, buf.String(), nil
}

func renderReminderEmail(r domain.Reminder) (subject, textBody, htmlBody string, err error) {
	subject = fmt.Sprintf("Напоминание о списании: %s (%s)", r.Name, r.Date)
	textBody = r.Text()
	var buf bytes.Buffer
	if err = reminderHTMLTmpl.Execute(&buf, reminderView{
		Name: r.Name, Amount: r.Amount, Date: r.Date,
	}); err != nil {
		return "", "", "", err
	}
	return subject, textBody, buf.String(), nil
}
