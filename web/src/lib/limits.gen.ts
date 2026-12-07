export const limits = {
  "SignupInput": {
    "name": {
      "minLength": 1,
      "maxLength": 80
    },
    "email": {
      "minLength": 3,
      "maxLength": 254
    },
    "password": {
      "minLength": 8,
      "maxLength": 72
    }
  },
  "LoginInput": {
    "email": {
      "minLength": 1,
      "maxLength": 254
    },
    "password": {
      "minLength": 1,
      "maxLength": 72
    }
  },
  "UploadInput": {
    "title": {
      "maxLength": 120
    }
  },
  "MeetingInput": {
    "title": {
      "minLength": 1,
      "maxLength": 120
    }
  },
  "SegmentInput": {
    "text": {
      "minLength": 1,
      "maxLength": 2000
    },
    "speaker_id": {
      "minimum": 1
    }
  },
  "SpeakerInput": {
    "name": {
      "minLength": 1,
      "maxLength": 60
    }
  },
  "ClipInput": {
    "title": {
      "minLength": 1,
      "maxLength": 120
    }
  },
  "ChatMessage": {
    "content": {
      "minLength": 1,
      "maxLength": 2000
    }
  },
  "AskInput": {
    "messages": {
      "minItems": 1,
      "maxItems": 40
    }
  },
  "SearchQuery": {
    "q": {
      "minLength": 2,
      "maxLength": 100
    }
  }
} as const;
