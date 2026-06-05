/**
 * 環境変数管理の状態管理 Store
 */

import { writable } from 'svelte/store';
import * as environmentAPI from '../../api/environment';

/**
 * 環境ストアの初期状態
 */
const initialState = {
  environments: [],
  currentEnvironment: null,
  activeEnvironment: null,
  variables: [],
  loading: false,
  error: null,
};

/**
 * 環境ストア
 */
function createEnvironmentStore() {
  const { subscribe, set, update } = writable(initialState);

  return {
    subscribe,

    /**
     * 環境一覧を読み込む
     */
    async loadEnvironments() {
      console.log('[environmentStore] loadEnvironments called');
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.listEnvironments();
        console.log('[environmentStore] loadEnvironments result:', result);
        update(state => ({
          ...state,
          environments: result.environments || [],
          loading: false,
        }));
      } catch (error) {
        console.error('[environmentStore] loadEnvironments error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
      }
    },

    /**
     * アクティブな環境を読み込む
     */
    async loadActiveEnvironment() {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.getActiveEnvironment();
        update(state => ({
          ...state,
          activeEnvironment: result.environment,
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
     * 環境を読み込む
     * @param {string} environmentID - 環境 ID
     */
    async loadEnvironment(environmentID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.getEnvironment(environmentID);
        update(state => ({
          ...state,
          currentEnvironment: result.environment,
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
     * 環境を作成する
     * @param {object} input - 環境作成の入力
     */
    async createEnvironment(input) {
      console.log('[environmentStore] createEnvironment called:', input);
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.createEnvironment(input);
        console.log('[environmentStore] createEnvironment API result:', result);
        
        // 環境一覧を再読み込み
        await this.loadEnvironments();
        
        update(state => ({
          ...state,
          loading: false,
        }));
        console.log('[environmentStore] createEnvironment completed');
        
        return result.environment;
      } catch (error) {
        console.error('[environmentStore] createEnvironment error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * 環境を更新する
     * @param {object} input - 環境更新の入力
     */
    async updateEnvironment(input) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await environmentAPI.updateEnvironment(input);
        
        // 環境一覧を再読み込み
        await this.loadEnvironments();
        
        // アクティブ環境を再読み込み（更新された環境がアクティブな場合に反映）
        await this.loadActiveEnvironment();
        
        update(state => ({
          ...state,
          loading: false,
        }));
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
     * 環境を削除する
     * @param {string} environmentID - 環境 ID
     */
    async deleteEnvironment(environmentID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await environmentAPI.deleteEnvironment(environmentID);
        update(state => ({
          ...state,
          environments: state.environments.filter(e => e.id !== environmentID),
          currentEnvironment: state.currentEnvironment?.ID === environmentID ? null : state.currentEnvironment,
          loading: false,
        }));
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
     * 環境をアクティブにする
     * @param {string} environmentID - 環境 ID
     */
    async setActiveEnvironment(environmentID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await environmentAPI.setActiveEnvironment(environmentID);
        await this.loadActiveEnvironment();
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
     * 指定されたノードに適用される全スコープの変数を読み込む
     * @param {object} input - 変数取得の入力
     */
    async loadVariablesForScope(input) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.listVariablesForScope(input);
        update(state => ({
          ...state,
          variables: result.variables || [],
          loading: false,
        }));
        return result.variables || [];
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
     * ストアをリセットする
     */
    reset() {
      set(initialState);
    },
  };
}

export const environmentStore = createEnvironmentStore();
