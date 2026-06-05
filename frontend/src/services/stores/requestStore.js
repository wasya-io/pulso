/**
 * リクエスト/レスポンス管理の状態管理 Store
 */

import { writable } from 'svelte/store';
import * as requestAPI from '../../api/request';

/**
 * リクエストストアの初期状態
 */
const initialState = {
  currentRequest: null,
  response: null,
  testResult: null,
  extractions: [],
  preReqResults: [],
  historyId: null,
  loading: false,
  error: null,
  curlCommand: null,
};

/**
 * リクエストストア
 */
function createRequestStore() {
  const { subscribe, set, update } = writable(initialState);

  return {
    subscribe,

    /**
     * リクエストを送信する
     * @param {object} input - リクエスト送信の入力
     */
    async sendRequest(input) {
      update(state => ({ ...state, loading: true, error: null, response: null }));
      try {
        const result = await requestAPI.sendRequest(input);
        update(state => ({
          ...state,
          response: result.Response,
          testResult: result.TestResult,
          extractions: result.Extractions || [],
          preReqResults: result.PreReqResults || [],
          historyId: result.HistoryID,
          loading: false,
        }));
        return result;
      } catch (error) {
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * curl コマンドを生成する
     * @param {object} input - curl 生成の入力
     */
    async generateCurl(input) {
      update(state => ({ ...state, loading: true, error: null, curlCommand: null }));
      try {
        const result = await requestAPI.generateCurl(input);
        update(state => ({
          ...state,
          curlCommand: result.CurlCommand,
          loading: false,
        }));
        return result.CurlCommand;
      } catch (error) {
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * 現在のリクエストを設定する
     * @param {object} request - リクエスト
     */
    setCurrentRequest(request) {
      update(state => ({ ...state, currentRequest: request }));
    },

    /**
     * レスポンスをクリアする
     */
    clearResponse() {
      update(state => ({
        ...state,
        response: null,
        testResult: null,
        extractions: [],
        preReqResults: [],
        historyId: null,
        curlCommand: null,
        error: null,
      }));
    },

    /**
     * ストアをリセットする
     */
    reset() {
      set(initialState);
    },
  };
}

export const requestStore = createRequestStore();
