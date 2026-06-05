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
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.listEnvironments();
        update(state => ({
          ...state,
          environments: result.Environments || [],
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
     * アクティブな環境を読み込む
     */
    async loadActiveEnvironment() {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.getActiveEnvironment();
        update(state => ({
          ...state,
          activeEnvironment: result.Environment,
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
          currentEnvironment: result.Environment,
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
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await environmentAPI.createEnvironment(input);
        update(state => ({
          ...state,
          environments: [...state.environments, { id: result.Environment.ID, name: result.Environment.Name }],
          loading: false,
        }));
        return result.Environment;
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
     * 環境を更新する
     * @param {object} input - 環境更新の入力
     */
    async updateEnvironment(input) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await environmentAPI.updateEnvironment(input);
        await this.loadEnvironments();
        if (input.environmentId === state.currentEnvironment?.ID) {
          await this.loadEnvironment(input.environmentId);
        }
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
          variables: result.Variables || [],
          loading: false,
        }));
        return result.Variables || [];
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
