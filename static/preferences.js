(function () {
  const THEMES = new Set(['original', 'light', 'graphite', 'jungle', 'sympathy']);
  const LANGUAGES = new Set(['ru', 'en']);

  function read(key, allowed, fallback) {
    try {
      const value = localStorage.getItem(key);
      return allowed.has(value) ? value : fallback;
    } catch (_) {
      return fallback;
    }
  }

  function save(key, value) {
    try {
      localStorage.setItem(key, value);
    } catch (_) {
      // Preferences are optional: the interface still works without storage.
    }
  }

  const state = {
    theme: read('kuske-theme', THEMES, 'original'),
    language: read('kuske-language', LANGUAGES, 'ru'),
  };

  function applyTheme(theme) {
    state.theme = THEMES.has(theme) ? theme : 'original';
    document.documentElement.dataset.theme = state.theme;
    save('kuske-theme', state.theme);
  }

  function setLanguage(language) {
    state.language = LANGUAGES.has(language) ? language : 'ru';
    document.documentElement.lang = state.language;
    save('kuske-language', state.language);
  }

  function text(ru, en) {
    return state.language === 'en' ? en : ru;
  }

  function applyTranslations(root = document) {
    document.documentElement.lang = state.language;

    root.querySelectorAll('[data-ru][data-en]').forEach(element => {
      element.textContent = state.language === 'en' ? element.dataset.en : element.dataset.ru;
    });

    root.querySelectorAll('[data-placeholder-ru][data-placeholder-en]').forEach(element => {
      element.placeholder = state.language === 'en'
        ? element.dataset.placeholderEn
        : element.dataset.placeholderRu;
    });

    root.querySelectorAll('[data-title-ru][data-title-en]').forEach(element => {
      element.title = state.language === 'en' ? element.dataset.titleEn : element.dataset.titleRu;
    });

    root.querySelectorAll('[data-aria-ru][data-aria-en]').forEach(element => {
      element.setAttribute('aria-label', state.language === 'en' ? element.dataset.ariaEn : element.dataset.ariaRu);
    });
  }

  applyTheme(state.theme);
  document.documentElement.lang = state.language;

  window.KuskeUI = {
    state,
    text,
    applyTheme,
    setLanguage,
    applyTranslations,
  };

  document.addEventListener('DOMContentLoaded', () => applyTranslations());
})();
