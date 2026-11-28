import { apiGet } from './apiClient';

const DiscogsAPI = {
    async searchReleases(query) {
        const data = await apiGet(`/discogs/search/releases?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },

    async searchMasters(query) {
        const data = await apiGet(`/discogs/search/masters?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },

    async searchArtists(query) {
        const data = await apiGet(`/discogs/search/artists?q=${encodeURIComponent(query)}`);
        return data?.data || [];
    },
};

export default DiscogsAPI;
