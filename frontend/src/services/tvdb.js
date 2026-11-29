import { apiGet } from './apiClient';

// TVDB-Suchergebnisse bleiben über TVDB-Endpunkte getrennt von den TMDB-Suchergebnissen.
const TVDBAPI = {
    async searchSeries(query) {
        const data = await apiGet(`/tvdb/search/series?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },

    async searchMovies(query) {
        const data = await apiGet(`/tvdb/search/movies?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },
};

export default TVDBAPI;
