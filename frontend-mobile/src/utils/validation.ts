/**
 * Validation Utilities
 */

import { VALIDATION } from '@config/constants';

/**
 * Validate Aptos address
 */
export const isValidAddress = (address: string): boolean => {
  if (!address) return false;

  // Check if it starts with 0x
  if (!address.startsWith('0x')) return false;

  // Check length (0x + 64 hex characters)
  if (address.length !== VALIDATION.addressLength) return false;

  // Check if it contains only hex characters
  const hexPattern = /^0x[a-fA-F0-9]{64}$/;
  return hexPattern.test(address);
};

/**
 * Validate mnemonic phrase
 */
export const isValidMnemonic = (mnemonic: string): boolean => {
  if (!mnemonic) return false;

  const words = mnemonic.trim().split(/\s+/);
  const wordCount = words.length;

  return (
    wordCount === VALIDATION.minMnemonicWords || wordCount === VALIDATION.maxMnemonicWords
  );
};

/**
 * Validate private key
 */
export const isValidPrivateKey = (privateKey: string): boolean => {
  if (!privateKey) return false;

  // Check if it starts with 0x
  if (!privateKey.startsWith('0x')) return false;

  // Check if it contains only hex characters (64 characters after 0x)
  const hexPattern = /^0x[a-fA-F0-9]{64}$/;
  return hexPattern.test(privateKey);
};

/**
 * Validate token amount
 */
export const isValidAmount = (amount: string): boolean => {
  if (!amount) return false;

  const numAmount = parseFloat(amount);
  return !isNaN(numAmount) && numAmount > 0;
};

/**
 * Validate email
 */
export const isValidEmail = (email: string): boolean => {
  if (!email) return false;

  const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailPattern.test(email);
};

/**
 * Validate password
 */
export const isValidPassword = (password: string): boolean => {
  if (!password) return false;

  return (
    password.length >= VALIDATION.minPasswordLength &&
    password.length <= VALIDATION.maxPasswordLength
  );
};

/**
 * Validate message length
 */
export const isValidMessage = (message: string): boolean => {
  if (!message) return false;

  return message.length > 0 && message.length <= VALIDATION.maxMessageLength;
};

/**
 * Sanitize input (remove potentially dangerous characters)
 */
export const sanitizeInput = (input: string): string => {
  return input.replace(/[<>]/g, '');
};

/**
 * Validate URL
 */
export const isValidUrl = (url: string): boolean => {
  try {
    new URL(url);
    return true;
  } catch {
    return false;
  }
};
