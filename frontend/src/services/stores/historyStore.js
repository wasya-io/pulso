/**
 * 履歴管理の状態管理 Store
 */

import { writable } from 'svelte/store';
import * as historyAPI from '../../api/history';
import logger from '../../api/logger';

/**
 * 履歴ストアの初期状態
 */
const initialState = {
  recentEntries: [],      // 最近の履歴（先頭5件固定）
  allEntries: [],         // ページング用の全履歴
  currentEntry: null,
  totalCount: 0,
  offset: 0,
  limit: 10,              // ページング用のデフォルトlimit（テスト用に10に変更）
  loading: false,
  loadingRecent: false,   // recentEntries のロード状態
  error: null,
};

/**
 * 履歴ストア
 */
function createHistoryStore() {
  const { subscribe, set, update } = writable(initialState);

  // 現在の状態を取得するヘルパー
  let currentState = initialState;
  subscribe(state => {
    currentState = state;
  });

  return {
    subscribe,

    /**
     * 最近の履歴を読み込む（先頭5件固定）
     */
    async loadRecentHistory() {
      update(state => ({ ...state, loadingRecent: true, error: null }));
      try {
        const result = await historyAPI.listHistory(0, 5);
        update(state => ({
          ...state,
          recentEntries: result.entries || [],
          loadingRecent: false,
        }));
      } catch (error) {
        update(state => ({
          ...state,
          loadingRecent: false,
          error: error.message,
        }));
      }
    },

    /**
     * 履歴一覧を読み込む（ページング用）
     * @param {number} offset - オフセット
     * @param {number} limit - 取得件数
     */
    async loadHistory(offset = 0, limit = 10) {
      logger.debug('[historyStore] loadHistory called', { offset, limit });
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await historyAPI.listHistory(offset, limit);
        logger.debug('[historyStore] loadHistory result', { 
          entriesCount: result.entries?.length || 0,
          totalCount: result.totalCount || 0,
          offset,
          limit
        });
        update(state => ({
          ...state,
          allEntries: result.entries || [],
          totalCount: result.totalCount || 0,
          offset,
          limit,
          loading: false,
        }));
      } catch (error) {
        logger.error('[historyStore] loadHistory error', { error: error.message, offset, limit });
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
      }
    },

    /**
     * 履歴エントリを読み込む
     * @param {string} historyID - 履歴 ID
     */
    async loadEntry(historyID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await historyAPI.getHistoryEntry(historyID);
        update(state => ({
          ...state,
          currentEntry: result.entry,
          loading: false,
        }));
      } catch (error) {
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
      }
    },

    /**
     * 次のページを読み込む
     */
    async loadNextPage() {
      logger.debug('[historyStore] loadNextPage called', { 
        currentOffset: currentState.offset,
        currentLimit: currentState.limit,
        nextOffset: currentState.offset + currentState.limit
      });
      const { offset, limit } = currentState;
      await this.loadHistory(offset + limit, limit);
    },

    /**
     * 前のページを読み込む
     */
    async loadPreviousPage() {
      const newOffset = Math.max(0, currentState.offset - currentState.limit);
      logger.debug('[historyStore] loadPreviousPage called', { 
        currentOffset: currentState.offset,
        currentLimit: currentState.limit,
        newOffset
      });
      const { limit } = currentState;
      await this.loadHistory(newOffset, limit);
    },

    /**
     * ストアをリセットする
     */
    reset() {
      set(initialState);
    },
  };
}

export const historyStore = createHistoryStore();
