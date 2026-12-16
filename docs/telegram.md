# Telegram Channel Setup

Outage notices are published to a single channel. The service does not address residents individually. Every member of the channel receives the same message in the Telegram client on that member's own phone.

Retain two values:

- The bot token, in the form `123456789:AAH...`
- The channel identifier, which begins with `-100`

Store both in `configs/telegram.yaml` on the machine that runs the service. Do not commit that file. Do not place the token in this document or in a chat transcript.

For this deployment the bot is `@SemihSokakKesintiBot` and the channel title is `Semih Sokak No 13 Kesinti`.

## 1. Create the bot

Open the verified `@BotFather` account. The username is exactly `@BotFather`.

Send `/start`, then `/newbot`. BotFather asks for two items:

1. A display name. Any name is acceptable.
2. A username. It must end in `bot` and must be unassigned.

Record the token from the reply. Do not share it. If it is exposed, revoke it in BotFather: `/mybots`, select the bot, open API Token, and choose Revoke current token.

BotFather only registers the bot. It does not attach an automatic reply. Until this service is running, `/start` produces no response. That conversation is also separate from the channel: a message posted to the channel does not appear there.

## 2. Create the channel

Create a new channel. A private channel is sufficient for the building. Title it `Semih Sokak No 13 Kesinti`.

Distribute the invitation link later, at the entrance or in the existing building group. Each household that joins receives the notice through its own Telegram client. A household without Telegram is outside the reach of this channel.

## 3. Appoint the bot as an administrator

Open channel information, then Administrators, then Add Administrator, and select `@SemihSokakKesintiBot`.

Leave Post Messages enabled. The remaining privileges may stay disabled.

The bot cannot read channel messages that were posted before it became an administrator. If you post a message in order to obtain the channel identifier, post it only after the administrator change has been saved.

## 4. Obtain the channel identifier

The channel identifier is not a personal account identifier. It begins with `-100`. A number that does not begin with `-100` belongs to a personal account. Do not use it as `chat_id`.

### By a temporary public username

Open channel information, then channel type, and set the channel to public. Assign a short username.

In a browser, with no spaces in the URL, open:

```text
https://api.telegram.org/bot<TOKEN>/getChat?chat_id=@<username>
```

The `id` field in the response is the channel identifier. Record it, then return the channel to private. The invitation link remains valid, and the identifier does not change.

If the response is `chat not found`, the bot is not an administrator. Save the administrator appointment and request the same URL again.

### From a message posted after the appointment

After the bot appears in the administrator list, post a new message in the channel. Then open:

```text
https://api.telegram.org/bot<TOKEN>/getUpdates
```

Read the identifier from the `channel_post` object:

```json
"channel_post": {
  "chat": {
    "id": -100xxxxxxxxxx,
    "title": "Semih Sokak No 13 Kesinti"
  }
}
```

An empty `result` array means either that the message predates the appointment or that the token in the URL belongs to a different bot. The username in BotFather and the bot in the channel administrator list must be the same `@...bot`. Post another message after the appointment and reload the page.

`ok: true` confirms only that the token is valid. It does not confirm that a channel identifier was returned.

## 5. Confirm that the bot can post

Substitute your own token and channel identifier:

```text
https://api.telegram.org/bot<TOKEN>/sendMessage?chat_id=<CHAT_ID>&text=Bot%20can%20post%20to%20the%20channel
```

The channel should display "Bot can post to the channel". You may delete the test message. Setup is complete at that point.

Do not store that URL. The token is embedded in it.

## 6. Store the credentials

Create `configs/telegram.yaml` beside the other config files:

```yaml
token: "<token>"
chatID: "-100xxxxxxxxxx"
```

`chatID` may be quoted or written as a number. It must start with `-100`. `.gitignore` excludes this file. A copy with a real token does not belong in the repository.

If the token has appeared in a screenshot, in browser history, or in a chat transcript, revoke it in BotFather before continuing. Close the old browser tab.
