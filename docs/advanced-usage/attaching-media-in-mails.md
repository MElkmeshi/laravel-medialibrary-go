---
title: Attaching media in mails
weight: 9
---

Use `MailAttachment` to create a native Laravel mail attachment backed by the media's storage disk:

```go
func sendFile(ctx context.Context, recipient mail.Recipient, media medialibrary.Media) error {
    attachment, err := medialibrary.From(ctx).MailAttachment(media, "")
    if err != nil {
        return err
    }
    return mail.To(recipient).Send(ctx, mail.Message{
        Subject: "Your file",
        Text: "The requested file is attached.",
        Attachments: []mail.Attachment{attachment},
    })
}
```

## Attaching a conversion

Pass the conversion name instead of `""` to attach a converted file.

## Customizing the attachment

By default, the attachment uses the stored filename. You can change the returned `mail.Attachment` before adding it to your message. Make sure the mail worker can still reach the file when sending queued mail.
