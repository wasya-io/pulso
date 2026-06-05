/**
 * フロントエンドログをバックエンドに転送するロガー
 */

import * as loggerHandler from '../../wailsjs/go/presentation/LoggerHandler';

/**
 * ログレベル
 */
export const LogLevel = {
  DEBUG: 'debug',
  INFO: 'info',
  WARN: 'warn',
  ERROR: 'error',
};

/**
 * データをシリアライズ可能な形式に変換
 * @param {any} data - シリアライズするデータ
 * @returns {object} シリアライズ可能なオブジェクト
 */
function serializeData(data) {
  if (!data) return {};
  
  try {
    // プリミティブ型はそのまま
    if (typeof data !== 'object') {
      return { value: data };
    }
    
    // Error オブジェクトは特別処理
    if (data instanceof Error) {
      return {
        name: data.name,
        message: data.message,
        stack: data.stack,
      };
    }
    
    // 配列の場合
    if (Array.isArray(data)) {
      return {
        type: 'array',
        length: data.length,
        items: data.map((item, index) => ({
          index,
          value: serializeData(item),
        })),
      };
    }
    
    // オブジェクトの場合
    const serialized = {};
    for (const key in data) {
      if (data.hasOwnProperty(key)) {
        const value = data[key];
        
        // 関数はスキップ
        if (typeof value === 'function') {
          serialized[key] = '[Function]';
          continue;
        }
        
        // undefined はスキップ
        if (value === undefined) {
          serialized[key] = '[undefined]';
          continue;
        }
        
        // null はそのまま
        if (value === null) {
          serialized[key] = null;
          continue;
        }
        
        // プリミティブ型はそのまま
        if (typeof value !== 'object') {
          serialized[key] = value;
          continue;
        }
        
        // ネストしたオブジェクトは再帰的に処理（深さ制限）
        try {
          serialized[key] = JSON.parse(JSON.stringify(value));
        } catch (err) {
          serialized[key] = '[Circular or Non-Serializable]';
        }
      }
    }
    
    return serialized;
  } catch (err) {
    return { error: 'Failed to serialize data', originalError: err.message };
  }
}

/**
 * バックエンドにログを送信
 * @param {string} level - ログレベル
 * @param {string} message - ログメッセージ
 * @param {any} data - 追加データ
 */
async function log(level, message, data = null) {
  try {
    const serializedData = data ? serializeData(data) : {};
    
    await loggerHandler.Log({
      level,
      message,
      data: serializedData,
    });
  } catch (err) {
    // ロガー自体のエラーは console.error にフォールバック
    console.error('[Logger] Failed to send log to backend:', err);
  }
}

/**
 * デバッグログ
 * @param {string} message - ログメッセージ
 * @param {any} data - 追加データ
 */
export function debug(message, data = null) {
  log(LogLevel.DEBUG, message, data);
}

/**
 * 情報ログ
 * @param {string} message - ログメッセージ
 * @param {any} data - 追加データ
 */
export function info(message, data = null) {
  log(LogLevel.INFO, message, data);
}

/**
 * 警告ログ
 * @param {string} message - ログメッセージ
 * @param {any} data - 追加データ
 */
export function warn(message, data = null) {
  log(LogLevel.WARN, message, data);
}

/**
 * エラーログ
 * @param {string} message - ログメッセージ
 * @param {any} data - 追加データ
 */
export function error(message, data = null) {
  log(LogLevel.ERROR, message, data);
}

/**
 * デフォルトエクスポート
 */
export default {
  debug,
  info,
  warn,
  error,
  LogLevel,
};
