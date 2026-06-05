/**
 * 履歴管理の状態管理 Store
 */

import { writable } from 'svelte/store';
import * as historyAPI from '../../api/history';

/**
 * 履歴ストアの初期状態
 */
const initialState = {
  entries: [],
  currentEntry: null,
  totalCount: 0,
  offset: 0,
  limit: 50,
  loading: false,
  error: null,
};

/**
 * 履歴ストア
 */
function createHistoryStore() {
  const { subscribe, set, update } = writable(initialState);

  return {
    subscribe,

    /**
     * 履歴一覧を読み込む
     * @param {number} offset - オフセット
     * @param {number} limit - 取得件数
     */
    async loadHistory(offset = 0, limit = 50) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await historyAPI.listHistory(offset, limit);
        update(state => ({
          ...state,
          entries: result.Entries || [],
          totalCount: result.TotalCount || 0,
          offset,
          limit,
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
     * 履歴エントリを読み込む
     * @param {string} historyID - 履歴 ID
     */
    async loadEntry(historyID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await historyAPI.getHistoryEntry(historyID);
        update(state => ({
          ...state,
          currentEntry: result.Entry,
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
      let currentOffset, currentLimit;
      update(state => {
        currentOffset = state.offset;
        currentLimit = state.limit;
        return state;
      });
      await this.loadHistory(currentOffset + currentLimit, currentLimit);
    },

    /**
     * 前のページを読み込む
     */
    async loadPreviousPage() {
      let currentOffset, currentLimit;
      update(state => {
        currentOffset = state.offset;
        currentLimit = state.limit;
        return state;
      });
      const newOffset = Math.max(0, currentOffset - currentLimit);
      await this.loadHistory(newOffset, currentLimit);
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
