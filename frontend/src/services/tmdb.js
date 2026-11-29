import { apiGet } from './apiClient';

const TMDBAPI = {
    async searchSeries(query) {
        const data = await apiGet(`/tmdb/search/series?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },

    async searchMovies(query) {
        const data = await apiGet(`/tmdb/search/movies?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },

    async getImdbId(tmdbId) {
        const data = await apiGet(`/tmdb/movies/${encodeURIComponent(tmdbId)}/imdb`);
        return data?.data?.imdb_id || '';
    },
};

export default TMDBAPI;
