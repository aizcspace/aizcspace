const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);

// Add support for additional file extensions
config.resolver.sourceExts.push('cjs');

// Configure asset extensions
config.resolver.assetExts.push(
  // Add custom asset extensions if needed
  'db',
  'mp3',
  'ttf',
  'otf',
  'png',
  'jpg'
);

module.exports = config;
