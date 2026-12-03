---
title: Attaching media in mails
weight: 9
---

Use `MailAttachment` to create a native Laravel mail attachment backed by the media's storage disk:

```go
attachment, err := library.MailAttachment(media, "")
if err != nil {
    return err
}
return mail.To(recipient).Send(ctx, mail.Message{
    Subject: "Your file",
    Text: "The requested file is attached.",
    Attachments: []mail.Attachment{attachment},
})
```

For a reusable mailable, return the same `mail.Message` from its `Build() mail.Message` method. `Build` takes no context, so resolve the media attachment in your application action and pass it into the mailable. Pass a conversion name to attach a derivative. The attachment uses the tracked file's basename and does not eagerly load it into memory.

Authorize the recipient in your application and ensure the mail worker can reach the selected disk. For queued mail, the file must still exist when delivery runs. Copy attachments into longer-lived storage when media may be deleted before then.
