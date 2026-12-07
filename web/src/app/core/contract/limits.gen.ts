export const limits = {
  "ProjectInput": {
    "name": {
      "maxLength": 120
    },
    "client": {
      "maxLength": 120
    }
  },
  "CommentInput": {
    "frame": {
      "minimum": 0
    },
    "author": {
      "maxLength": 80
    },
    "body": {
      "maxLength": 2000
    },
    "drawing": {
      "maxItems": 50
    }
  },
  "CommentEditInput": {
    "body": {
      "maxLength": 2000
    },
    "drawing": {
      "maxItems": 50
    }
  },
  "DecisionInput": {
    "author": {
      "maxLength": 80
    }
  },
  "ConfirmationInput": {
    "author": {
      "maxLength": 80
    }
  },
  "Stroke": {
    "points": {
      "maxItems": 500
    }
  },
  "ChatMessage": {
    "content": {
      "minLength": 1,
      "maxLength": 2000
    }
  },
  "AssistantInput": {
    "messages": {
      "minItems": 1,
      "maxItems": 40
    }
  }
} as const;
