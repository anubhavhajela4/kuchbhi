package leetcode

const profileQuery = `
query leetcodeProfile($username: String!, $recentLimit: Int!, $acceptedLimit: Int!) {
  matchedUser(username: $username) {
    username
    profile {
      realName
      userAvatar
      ranking
      reputation
    }
    submitStatsGlobal {
      acSubmissionNum {
        difficulty
        count
        submissions
      }
    }
    languageProblemCount {
      languageName
      problemsSolved
    }
    tagProblemCounts {
      fundamental {
        tagName
        tagSlug
        problemsSolved
      }
      intermediate {
        tagName
        tagSlug
        problemsSolved
      }
      advanced {
        tagName
        tagSlug
        problemsSolved
      }
    }
    badges {
      displayName
      icon
    }
    userCalendar {
      streak
      totalActiveDays
      activeYears
      submissionCalendar
    }
  }
  userContestRanking(username: $username) {
    attendedContestsCount
    rating
    globalRanking
    topPercentage
  }
  userContestRankingHistory(username: $username) {
    attended
    rating
    ranking
    finishTimeInSeconds
    contest {
      title
      startTime
    }
  }
  recentSubmissionList(username: $username, limit: $recentLimit) {
    id
    title
    titleSlug
    timestamp
    statusDisplay
    lang
  }
  recentAcSubmissionList(username: $username, limit: $acceptedLimit) {
    id
    title
    titleSlug
    timestamp
  }
}
`

const questionQuery = `
query leetcodeQuestion($titleSlug: String!) {
  question(titleSlug: $titleSlug) {
    questionId
    title
    titleSlug
    difficulty
    topicTags {
      name
      slug
    }
  }
}
`
