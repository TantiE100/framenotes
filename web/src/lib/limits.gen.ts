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
  "PresentationInput": {
    "prompt": {
      "minLength": 1,
      "maxLength": 4000
    },
    "template_id": {
      "minimum": 1
    },
    "uploads": {
      "maxItems": 20
    }
  },
  "PresentationPatch": {
    "title": {
      "minLength": 1,
      "maxLength": 120
    },
    "revision": {
      "minimum": 0
    }
  },
  "PreferenceInput": {
    "text": {
      "minLength": 3,
      "maxLength": 200
    }
  },
  "RunInput": {
    "message": {
      "minLength": 1,
      "maxLength": 4000
    },
    "uploads": {
      "maxItems": 10
    }
  },
  "TemplateImport": {
    "upload_id": {
      "minimum": 1
    },
    "name": {
      "minLength": 1,
      "maxLength": 120
    }
  },
  "TemplatePatch": {
    "name": {
      "minLength": 1,
      "maxLength": 120
    }
  },
  "TemplateCopyInput": {
    "name": {
      "minLength": 1,
      "maxLength": 120
    }
  },
  "TitleElement": {
    "text": {
      "minLength": 1,
      "maxLength": 80
    }
  },
  "TextElement": {
    "text": {
      "minLength": 1,
      "maxLength": 400
    }
  },
  "BulletsElement": {
    "heading": {
      "maxLength": 60
    },
    "items": {
      "minItems": 1,
      "maxItems": 6,
      "itemMinLength": 1,
      "itemMaxLength": 120
    }
  },
  "QuoteElement": {
    "text": {
      "minLength": 1,
      "maxLength": 300
    },
    "author": {
      "maxLength": 80
    }
  },
  "SetNotesEdit": {
    "notes": {
      "maxLength": 2000
    }
  },
  "SetTableEdit": {
    "header": {
      "minItems": 1,
      "maxItems": 6,
      "itemMaxLength": 60
    },
    "rows": {
      "minItems": 1,
      "maxItems": 12
    }
  },
  "SetChartEdit": {
    "category": {
      "minLength": 1,
      "maxLength": 64
    },
    "series": {
      "maxLength": 64
    },
    "unit": {
      "maxLength": 12
    }
  },
  "SearchQuery": {
    "q": {
      "minLength": 1,
      "maxLength": 100
    }
  }
} as const;
